package compiler

import (
	"fmt"
	"reflect"
	"shark/ast"
	"shark/bytecode"
	"shark/code"
	"shark/exception"
	"shark/object"
	"shark/token"
	"shark/types"
	"sort"
)

type Compiler struct {
	lastCompiledType types.ISharkType
	symbolTable      *SymbolTable
	upToPos          *token.Position
	memberPosition   *token.Position
	memberSymbol     Symbol
	scopes           []CompilationScope
	constants        []object.Object
	scopeIndex       int
	customTypes      map[string]types.TSharkCustom
	conditionalTypes map[*ast.IfExpression][]types.ISharkType
}

type EmittedInstruction struct {
	opcode   code.Opcode
	position int
}

type CompilationScope struct {
	instructions        code.Instructions
	lastInstruction     EmittedInstruction
	previousInstruction EmittedInstruction
	returnExpected      types.ISharkType
}

func New(upToPos ...token.Position) *Compiler {
	mainScope := CompilationScope{
		instructions:        code.Instructions{},
		lastInstruction:     EmittedInstruction{},
		previousInstruction: EmittedInstruction{},
	}

	SymbolTable := NewSymbolTable()

	for i, v := range object.Builtins {
		SymbolTable.DefineBuiltin(i, v.Name, v.Builtin.FuncType)
	}

	var pos *token.Position

	if len(upToPos) == 0 {
		pos = nil
	} else {
		pos = &upToPos[0]
	}

	return &Compiler{
		scopes:           []CompilationScope{mainScope},
		scopeIndex:       0,
		constants:        []object.Object{},
		symbolTable:      SymbolTable,
		upToPos:          pos,
		lastCompiledType: types.TSharkNull{},
		customTypes:      make(map[string]types.TSharkCustom),
	}
}

func NewWithState(symbolTable *SymbolTable, constants []object.Object, upToPos ...token.Position) *Compiler {
	c := New(upToPos...)
	c.symbolTable = symbolTable
	c.constants = constants

	return c
}

func (c *Compiler) currentInstructions() code.Instructions {
	return c.scopes[c.scopeIndex].instructions
}

func (c *Compiler) Compile(node ast.Node) (*exception.SharkError, bool) {
	if c.upToPos != nil {
		nodePos := node.TokenPos()

		if nodePos.Line > c.upToPos.Line {
			return nil, true
		}
	}
	switch node := node.(type) {
	case *ast.Program:
		for _, statement := range node.Statements {
			if err, stopped := c.Compile(statement); err != nil || stopped {
				return err, stopped
			}
		}
	case *ast.ExpressionStatement:
		if err, stopped := c.Compile(node.Expression); err != nil || stopped {
			return err, stopped
		}
		c.emit(c.lastCompiledType, code.OpPop)
	case *ast.PostfixExpression:
		ident, ok := node.Left.(*ast.Identifier)
		if !ok {
			return newSharkError(
				exception.SharkErrorIdentifierExpected, node.Token.Literal,
				"Identifier expected for postfix expression",
				exception.NewSharkErrorCause(fmt.Sprintf("cannot use type %T", node.Left), node.Token.Pos),
			), false
		}
		symbol, ok := c.symbolTable.Resolve(ident.Value)
		if !ok {
			return newSharkError(
				exception.SharkErrorIdentifierNotFound, ident.Value,
				"Variable not found for postfix expression",
				exception.NewSharkErrorCause("Variable not found for postfix expression", node.Token.Pos),
			), false
		}
		if !symbol.VariadicType && !symbol.Mutable {
			return newSharkError(exception.SharkErrorImmutableValue, ident.Value,
				"Add the 'mut' keyword before the variable name to make it mutable, or use the 'var' keyword to declare the variable",
				exception.NewSharkErrorCause("Cannot reassign value to a constant", node.Token.Pos),
			), false
		}
		if _, err := c.unaryResult(node.Operator, symbolValueType(symbol), node.Token.Pos); err != nil {
			return err, false
		}
		c.loadSymbol(symbol)
		switch node.Operator {
		case "++":
			if symbol.Scope == GlobalScope {
				c.emit(symbolValueType(symbol), code.OpIncrementGlobal, symbol.Index)
			} else {
				c.emit(symbolValueType(symbol), code.OpIncrementLocal, symbol.Index)
			}
		case "--":
			if symbol.Scope == GlobalScope {
				c.emit(symbolValueType(symbol), code.OpDecrementGlobal, symbol.Index)
			} else {
				c.emit(symbolValueType(symbol), code.OpDecrementLocal, symbol.Index)
			}
		}
	case *ast.InfixExpression:
		if member, ok := node.Left.(*ast.MemberExpression); ok {
			switch node.Operator {
			case "=":
				return c.compileStructMember(member, node.Right)
			case "+=", "-=", "*=", "/=":
				return structError(node.Token.Pos, "Use '=' for struct member assignment"), false
			}
		}
		var resultType types.ISharkType
		if node.Operator == "&&" || node.Operator == "||" {
			if err, stopped := c.Compile(node.Left); err != nil || stopped {
				return err, stopped
			}
			leftType := c.lastCompiledType
			if node.Operator == "&&" {
				c.emit(types.TSharkBool{}, code.OpTrue)
				c.emit(types.TSharkBool{}, code.OpAnd)
				branch := c.emit(types.TSharkBool{}, code.OpJumpNotTruthy, 9999)
				if err, stopped := c.Compile(node.Right); err != nil || stopped {
					return err, stopped
				}
				if _, err := c.binaryExpressionResult(node.Operator, node.Left, node.Right, leftType, c.lastCompiledType, node.Token.Pos); err != nil {
					return err, false
				}
				c.emit(types.TSharkBool{}, code.OpTrue)
				c.emit(types.TSharkBool{}, code.OpAnd)
				done := c.emit(types.TSharkBool{}, code.OpJump, 9999)
				c.changeOperand(branch, len(c.currentInstructions()))
				c.emit(types.TSharkBool{}, code.OpFalse)
				c.changeOperand(done, len(c.currentInstructions()))
			} else {
				c.emit(types.TSharkBool{}, code.OpFalse)
				c.emit(types.TSharkBool{}, code.OpOr)
				branch := c.emit(types.TSharkBool{}, code.OpJumpNotTruthy, 9999)
				c.emit(types.TSharkBool{}, code.OpTrue)
				done := c.emit(types.TSharkBool{}, code.OpJump, 9999)
				c.changeOperand(branch, len(c.currentInstructions()))
				if err, stopped := c.Compile(node.Right); err != nil || stopped {
					return err, stopped
				}
				if _, err := c.binaryExpressionResult(node.Operator, node.Left, node.Right, leftType, c.lastCompiledType, node.Token.Pos); err != nil {
					return err, false
				}
				c.emit(types.TSharkBool{}, code.OpFalse)
				c.emit(types.TSharkBool{}, code.OpOr)
				c.changeOperand(done, len(c.currentInstructions()))
			}
			return nil, false
		}
		if node.Operator != "=" &&
			node.Operator != "+=" &&
			node.Operator != "-=" &&
			node.Operator != "*=" &&
			node.Operator != "/=" {
			if err, stopped := c.Compile(node.Left); err != nil || stopped {
				return err, stopped
			}
			leftType := c.lastCompiledType
			if err, stopped := c.Compile(node.Right); err != nil || stopped {
				return err, stopped
			}
			var err *exception.SharkError
			resultType, err = c.binaryExpressionResult(node.Operator, node.Left, node.Right, leftType, c.lastCompiledType, node.Token.Pos)
			if err != nil {
				return err, false
			}
		}
		switch node.Operator {
		case "..":
			c.emit(resultType, code.OpRange)
		case "+":
			c.emit(resultType, code.OpAdd)
		case "-":
			c.emit(resultType, code.OpSub)
		case "*":
			c.emit(resultType, code.OpMul)
		case "**":
			c.emit(resultType, code.OpPower)
		case "/":
			c.emit(resultType, code.OpDiv)
		case "==":
			c.emit(types.TSharkBool{}, code.OpEqual)
		case "=", "+=", "-=", "*=", "/=":
			identLeft, ok := node.Left.(*ast.Identifier)
			if !ok {
				return newSharkError(
					exception.SharkErrorIdentifierExpected, node.Token.Literal,
					"Make sure to use a variable for reassignment",
					exception.NewSharkErrorCause("left value must be an identifier, but is not", node.Token.Pos),
				), false
			}
			symbolLeft, ok := c.symbolTable.Resolve(identLeft.Value)
			if !ok {
				return newSharkError(
					exception.SharkErrorIdentifierNotFound, identLeft.Value,
					"Make sure the variable is defined before using it",
					exception.NewSharkErrorCause("Variable not found for reassignment", node.Token.Pos),
				), false
			}
			if !symbolLeft.VariadicType && !symbolLeft.Mutable {
				return newSharkError(exception.SharkErrorImmutableValue, identLeft.Value,
					"Add the 'mut' keyword before the variable name to make it mutable, or use the 'var' keyword to declare the variable",
					exception.NewSharkErrorCause("Cannot reassign value to a constant", node.Token.Pos),
				), false
			}

			identRight, ok := node.Right.(*ast.Identifier)
			if ok {
				symbolRight, ok := c.symbolTable.Resolve(identRight.Value)
				if !ok {
					return newSharkError(
						exception.SharkErrorIdentifierNotFound, identRight.Value,
						"Make sure the variable is defined before using it",
						exception.NewSharkErrorCause("Variable not found for reassignment", node.Token.Pos),
					), false
				}
				if node.Operator == "=" && !compatibleReturnType(c.resolveType(symbolLeft.ObjType), symbolValueType(symbolRight)) && !symbolLeft.VariadicType {
					return newSharkError(exception.SharkErrorTypeMismatch, symbolRight.ObjType.SharkTypeString(),
						"Declare the variable with 'var' keyword instead",
						exception.NewSharkErrorCause(fmt.Sprintf("Cannot assign type '%s' to type '%s'", symbolRight.ObjType.SharkTypeString(), symbolLeft.ObjType.SharkTypeString()), node.Token.Pos),
					), false
				}
			}

			index := symbolLeft.Index

			var op code.Opcode

			switch node.Operator {
			case "+=":
				op = code.OpAdd
			case "-=":
				op = code.OpSub
			case "*=":
				op = code.OpMul
			case "/=":
				op = code.OpDiv
			}

			var localitySet, localityGet code.Opcode

			if symbolLeft.Scope == GlobalScope {
				localitySet = code.OpSetGlobal
				localityGet = code.OpGetGlobal
			} else {
				localitySet = code.OpSetLocal
				localityGet = code.OpGetLocal
			}

			if node.Operator != "=" {
				c.emit(symbolLeft.ObjType, localityGet, index)
				if err, stopped := c.Compile(node.Right); err != nil || stopped {
					return err, stopped
				}
				result, err := c.binaryResult(node.Operator[:1], symbolValueType(symbolLeft), c.lastCompiledType, node.Token.Pos)
				if err != nil {
					return err, false
				}
				c.emit(result, op)
			} else {
				if err, stopped := c.compileStructContext(node.Right, c.resolveType(symbolLeft.ObjType)); err != nil || stopped {
					return err, stopped
				}
			}
			resolvedSymbolType := c.resolveType(symbolLeft.ObjType)
			if resolvedSymbolType != nil && !(compatibleReturnType(resolvedSymbolType, c.lastCompiledType) && (node.Operator != "=" || c.expressionCompatible(resolvedSymbolType, c.lastCompiledType, node.Right))) && !symbolLeft.VariadicType {
				return newSharkError(exception.SharkErrorTypeMismatch, c.lastCompiledType.SharkTypeString(),
					"Declare the variable with 'var' keyword instead",
					exception.NewSharkErrorCause(fmt.Sprintf("Cannot assign type '%s' to type '%s'", c.lastCompiledType.SharkTypeString(), resolvedSymbolType.SharkTypeString()), node.Token.Pos),
				), false
			}
			c.emit(c.lastCompiledType, localitySet, index)
			c.emit(symbolValueType(symbolLeft), localityGet, index)
		case "!=":
			c.emit(types.TSharkBool{}, code.OpNotEqual)
		case "<":
			c.emit(types.TSharkBool{}, code.OpLessThan)
		case "<=":
			c.emit(types.TSharkBool{}, code.OpLessThanEqual)
		case ">":
			c.emit(types.TSharkBool{}, code.OpGreaterThan)
		case ">=":
			c.emit(types.TSharkBool{}, code.OpGreaterThanEqual)
		default:
			return newSharkError(exception.SharkErrorUnknownOperator, node.Operator,
				"Try using an other operator, such as '&&' or '+'",
				exception.NewSharkErrorCause("Invalid operator for infix expression", node.Token.Pos),
			), false
		}
	case *ast.PrefixExpression:
		switch node.Operator {
		case "!":
			if err, stopped := c.Compile(node.Right); err != nil || stopped {
				return err, stopped
			}
			c.emit(types.TSharkBool{}, code.OpBang)
		case "-":
			if err, stopped := c.Compile(node.Right); err != nil || stopped {
				return err, stopped
			}
			result, err := c.unaryResult(node.Operator, c.lastCompiledType, node.Token.Pos)
			if err != nil {
				return err, false
			}
			c.emit(result, code.OpMinus)
		case "++":
			if node.RightIdent == nil {
				return newSharkError(exception.SharkErrorIdentifierExpected, node.Token.Literal,
					"Only variables can be used for '++' operator",
					exception.NewSharkErrorCause("Operator not followed by variable", node.Token.Pos),
				), false
			}
			symbol, ok := c.symbolTable.Resolve(node.RightIdent.Value)
			if !ok {
				return newSharkError(exception.SharkErrorIdentifierNotFound, node.RightIdent.Value,
					"Make sure the variable is defined before using it",
					exception.NewSharkErrorCause("Variable not found", node.Token.Pos),
				), false
			}
			if !symbol.VariadicType && !symbol.Mutable {
				return newSharkError(exception.SharkErrorImmutableValue, node.RightIdent.Value,
					"Add the 'mut' keyword before the variable name to make it mutable, or use the 'var' keyword to declare the variable",
					exception.NewSharkErrorCause("Cannot reassign value to a constant", node.Token.Pos),
				), false
			}
			if _, err := c.unaryResult(node.Operator, symbolValueType(symbol), node.Token.Pos); err != nil {
				return err, false
			}
			if symbol.Scope == GlobalScope {
				c.emit(symbol.ObjType, code.OpIncrementGlobal, symbol.Index)
			} else {
				c.emit(symbol.ObjType, code.OpIncrementLocal, symbol.Index)
			}
			c.loadSymbol(symbol)
			c.lastCompiledType = symbolValueType(symbol)
		case "--":
			if node.RightIdent == nil {
				return newSharkError(exception.SharkErrorIdentifierExpected, node.Token.Literal,
					"Only variables can be used for '--' operator",
					exception.NewSharkErrorCause("Operator noy followed by variable", node.Token.Pos),
				), false
			}
			symbol, ok := c.symbolTable.Resolve(node.RightIdent.Value)
			if !ok {
				return newSharkError(exception.SharkErrorIdentifierNotFound, node.RightIdent.Value,
					"Make sure the variable is defined before using it",
					exception.NewSharkErrorCause("Variable not found", node.Token.Pos),
				), false
			}
			if !symbol.VariadicType && !symbol.Mutable {
				return newSharkError(exception.SharkErrorImmutableValue, node.RightIdent.Value,
					"Add the 'mut' keyword before the variable name to make it mutable, or use the 'var' keyword to declare the variable",
					exception.NewSharkErrorCause("Cannot reassign value to a constant", node.Token.Pos),
				), false
			}
			if _, err := c.unaryResult(node.Operator, symbolValueType(symbol), node.Token.Pos); err != nil {
				return err, false
			}
			if symbol.Scope == GlobalScope {
				c.emit(symbol.ObjType, code.OpDecrementGlobal, symbol.Index)
			} else {
				c.emit(symbol.ObjType, code.OpDecrementLocal, symbol.Index)
			}
			c.loadSymbol(symbol)
			c.lastCompiledType = symbolValueType(symbol)
		case "...":
			if err, stopped := c.Compile(node.Right); err != nil || stopped {
				return err, stopped
			}
			result, err := c.unaryResult(node.Operator, c.lastCompiledType, node.Token.Pos)
			if err != nil {
				return err, false
			}
			c.emit(result, code.OpSpread)
		default:
			return newSharkError(exception.SharkErrorUnknownOperator, node.Operator,
				"Try using an other operator",
				exception.NewSharkErrorCause("Invalid operator for prefix expression", node.Token.Pos),
			), false
		}
	case *ast.DoubleLiteral:
		double := &object.Double{Value: node.Value}
		c.emit(types.TSharkDouble{}, code.OpConstant, c.addConstant(double))
	case *ast.IntegerLiteral:
		integer := &object.Int64{Value: node.Value}
		c.emit(types.TSharkI64{}, code.OpConstant, c.addConstant(integer))
	case *ast.Boolean:
		if node.Value {
			c.emit(types.TSharkBool{}, code.OpTrue)
		} else {
			c.emit(types.TSharkBool{}, code.OpFalse)
		}
	case *ast.IfExpression:
		//FIXME: No new scope is created for block statements inside "if" and "else"
		if err, stopped := c.Compile(node.Condition); err != nil || stopped {
			return err, stopped
		}
		jumpNotTruthyPos := c.emit(types.TSharkAny{}, code.OpJumpNotTruthy, 9999)

		consequenceStart := len(c.currentInstructions())
		if err, stopped := c.Compile(node.Consequence); err != nil || stopped {
			return err, stopped
		}

		consequenceType, consequenceReturns := c.finishConditionalBranch(len(c.currentInstructions()) == consequenceStart)

		jumpPos := c.emit(types.TSharkAny{}, code.OpJump, 9999)

		afterConsequencePos := len(c.currentInstructions())
		c.changeOperand(jumpNotTruthyPos, afterConsequencePos)

		var alternativeType types.ISharkType
		var alternativeReturns bool
		if node.Alternative == nil || len(node.Alternative.Statements) == 0 {
			c.emit(types.TSharkNull{}, code.OpNull)
			alternativeType = types.TSharkNull{}
		} else {
			alternativeStart := len(c.currentInstructions())
			if err, stopped := c.Compile(node.Alternative); err != nil || stopped {
				return err, stopped
			}
			alternativeType, alternativeReturns = c.finishConditionalBranch(len(c.currentInstructions()) == alternativeStart)
		}
		afterAlternativePos := len(c.currentInstructions())
		c.changeOperand(jumpPos, afterAlternativePos)
		c.rememberConditionalTypes(node, consequenceType, alternativeType, consequenceReturns, alternativeReturns)
		switch {
		case consequenceReturns:
			c.lastCompiledType = alternativeType
		case alternativeReturns:
			c.lastCompiledType = consequenceType
		case types.SharkDisplayType(consequenceType) == types.SharkDisplayType(alternativeType):
			c.lastCompiledType = consequenceType
		default:
			c.lastCompiledType = types.TSharkAny{}
		}
	case *ast.WhileStatement:
		//FIXME: No new scope is created for block statements inside "while"
		conditionPos := len(c.currentInstructions())
		lastCompiledType := c.lastCompiledType
		if err, stopped := c.Compile(node.Condition); err != nil || stopped {
			return err, stopped
		}
		jumpNotTruthyPos := c.emit(lastCompiledType, code.OpJumpNotTruthy, 9999)

		if err, stopped := c.Compile(node.Body); err != nil || stopped {
			return err, stopped
		}

		c.emit(types.TSharkNull{}, code.OpJump, conditionPos)

		afterBodyPos := len(c.currentInstructions())
		c.changeOperand(jumpNotTruthyPos, afterBodyPos)
	case *ast.BlockStatement:
		for _, statement := range node.Statements {
			if err, stopped := c.Compile(statement); err != nil || stopped {
				return err, stopped
			}
		}
	case *ast.ThisExpression:
		return c.compileThis(node, false)
	case *ast.StructDefinition:
		return c.compileStructDefinition(node)
	case *ast.MemberExpression:
		return c.compileStructMember(node, nil)
	case *ast.StructLiteral:
		return structError(node.TokenPos(), "Positional struct literal requires a declared struct type"), false
	case *ast.LetStatement:
		symbol, ok := c.symbolTable.Resolve(node.Name.Value)
		if ok {
			return newSharkError(exception.SharkErrorDuplicateIdentifier, node.Name.Value,
				"Remove 'let' before the variable name",
				exception.NewSharkErrorCause("Cannot use let to reassign value to an existing variable", node.Token.Pos),
			), false
		}

		if err, stopped := c.compileStructContext(node.Value, c.resolveType(node.Name.DefinedType)); err != nil || stopped {
			return err, stopped
		}
		statementType := c.lastCompiledType
		// check if node type is the same as the given type
		resolvedType := c.resolveType(node.Name.DefinedType)
		if resolvedType != nil && !c.expressionCompatible(resolvedType, c.lastCompiledType, node.Value) {
			if !c.expressionCompatible(node.Name.DefinedType, c.lastCompiledType, node.Value) {
				return newSharkError(exception.SharkErrorTypeMismatch, c.lastCompiledType.SharkTypeString(),
					"Check the type of the value",
					exception.NewSharkErrorCause(fmt.Sprintf("Cannot assign type '%s' to type '%s'", c.lastCompiledType.SharkTypeString(), node.Name.DefinedType.SharkTypeString()), node.Token.Pos),
				), false
			}

			statementType = node.Name.DefinedType
		}
		if resolvedType != nil {
			// Keep the actual signature when the annotation is the generic func type.
			if f, ok := resolvedType.(types.TSharkFuncType); !ok || f.ArgsList != nil || f.ReturnT != nil {
				// Preserve concrete field inference from a struct initializer.
				if _, isStruct := resolvedType.(types.TSharkStruct); !isStruct {
					statementType = resolvedType
				} else if _, concrete := statementType.(types.TSharkStruct); !concrete {
					statementType = resolvedType
				}
			}
		}
		symbol = c.symbolTable.Define(node.Name.Value, node.Name.Mutable, node.Name.IsVariadic, statementType, &node.Name.Token.Pos)

		if symbol.Scope == GlobalScope {
			c.emit(symbol.ObjType, code.OpSetGlobal, symbol.Index)
		} else {
			c.emit(symbol.ObjType, code.OpSetLocal, symbol.Index)
		}
	case *ast.TupleDeconstruction:
		// check if the right value is an identifier tuple
		rightIdent, ok := node.Value.(*ast.Identifier)
		var tupleType types.TSharkTuple
		if ok {
			// check if ident is a tuple
			symbol, ok := c.symbolTable.Resolve(rightIdent.Value)
			if !ok {
				return newSharkError(exception.SharkErrorIdentifierNotFound, rightIdent.Value,
					"Make sure the variable is defined before using it with the 'let' keyword",
					exception.NewSharkErrorCause("Variable not found for tuple deconstruction", node.Token.Pos),
				), false
			}
			if _, ok := symbol.ObjType.(types.TSharkTuple); !ok {
				return newSharkError(exception.SharkErrorTypeMismatch, symbol.ObjType.SharkTypeString(),
					"Use a tuple for tuple deconstruction",
					exception.NewSharkErrorCause(fmt.Sprintf("Cannot deconstruct type '%s'", symbol.ObjType.SharkTypeString()), node.Token.Pos),
				), false
			}
			tupleType = symbol.ObjType.(types.TSharkTuple)
			c.loadSymbol(symbol)
		} else {
			if err, stopped := c.Compile(node.Value); err != nil || stopped {
				return err, stopped
			}
			if _, ok := c.lastCompiledType.(types.TSharkTuple); !ok {
				return newSharkError(exception.SharkErrorTypeMismatch, c.lastCompiledType.SharkTypeString(),
					"Use a tuple for tuple deconstruction",
					exception.NewSharkErrorCause(fmt.Sprintf("Cannot deconstruct type '%s'", c.lastCompiledType.SharkTypeString()), node.Token.Pos),
				), false
			}
			tupleType = c.lastCompiledType.(types.TSharkTuple)
		}
		if len(node.Names) != len(tupleType.Collection) {
			return newSharkError(exception.SharkErrorTypeMismatch, tupleType.SharkTypeString(),
				"Match the number of tuple elements and bindings",
				exception.NewSharkErrorCause(fmt.Sprintf("Expected %d bindings, got %d", len(tupleType.Collection), len(node.Names)), node.Token.Pos),
			), false
		}
		c.emit(c.lastCompiledType, code.OpTupleDeconstruct, len(node.Names))
		for i, name := range node.Names {
			symbol, ok := c.symbolTable.Resolve(name.Value)
			if ok {
				return newSharkError(exception.SharkErrorDuplicateIdentifier, name.Value,
					"Remove 'let' before the variable name",
					exception.NewSharkErrorCause("Cannot use let to reassign value to an existing variable", node.Token.Pos),
				), false
			}
			symbol = c.symbolTable.Define(name.Value, name.Mutable, name.IsVariadic, tupleType.Collection[i], &name.Token.Pos)
			if symbol.Scope == GlobalScope {
				c.emit(c.lastCompiledType, code.OpSetGlobal, symbol.Index)
			} else {
				c.emit(c.lastCompiledType, code.OpSetLocal, symbol.Index)
			}
		}
	case *ast.Identifier:
		symbol, ok := c.symbolTable.Resolve(node.Value)
		if !ok {
			return newSharkError(exception.SharkErrorIdentifierNotFound, node.Value,
				fmt.Sprintf("You must define '%s' before using it with the 'let' keyword", node.Value),
				exception.NewSharkErrorCause(fmt.Sprintf("identifier '%s' is not defined", node.Value), node.Token.Pos),
			), false
		}
		c.loadSymbol(symbol)
		c.lastCompiledType = symbolValueType(symbol)
	case *ast.StringLiteral:
		str := &object.String{Value: node.Value}
		c.emit(types.TSharkString{}, code.OpConstant, c.addConstant(str))
	case *ast.ArrayLiteral:
		var elementType types.ISharkType
		for _, element := range node.Elements {
			if err, stopped := c.Compile(element); err != nil || stopped {
				return err, stopped
			}
			if elementType == nil {
				elementType = c.lastCompiledType
			} else if types.SharkDisplayType(elementType) != types.SharkDisplayType(c.lastCompiledType) {
				elementType = types.TSharkAny{}
			}

		}
		c.emit(types.TSharkArray{Collection: elementType}, code.OpArray, len(node.Elements))
	case *ast.TupleLiteral:
		var elementTypes []types.ISharkType
		for _, element := range node.Elements {
			if err, stopped := c.Compile(element); err != nil || stopped {
				return err, stopped
			}
			elementTypes = append(elementTypes, c.lastCompiledType)
		}
		c.emit(types.TSharkTuple{Collection: elementTypes}, code.OpTuple, len(node.Elements))
	case *ast.HashLiteral:
		var keyType, valueType types.ISharkType
		var keys []ast.Expression
		for key := range node.Pairs {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool {
			return keys[i].String() < keys[j].String()
		})
		for _, key := range keys {
			if err, stopped := c.Compile(key); err != nil || stopped {
				return err, stopped
			}
			if err := c.checkHashKey(c.lastCompiledType, key.TokenPos()); err != nil {
				return err, false
			}
			if keyType == nil {
				keyType = c.lastCompiledType
			} else if typeName(keyType) != typeName(c.lastCompiledType) {
				keyType = types.TSharkAny{}
			}
			if err, stopped := c.Compile(node.Pairs[key]); err != nil || stopped {
				return err, stopped
			}
			if valueType == nil {
				valueType = c.lastCompiledType
			} else if types.SharkDisplayType(valueType) != types.SharkDisplayType(c.lastCompiledType) {
				valueType = types.TSharkAny{}
			}
		}

		c.emit(types.TSharkHashMap{Indexes: keyType, Collects: valueType}, code.OpHash, len(node.Pairs)*2)
	case *ast.IndexExpression:
		if err, stopped := c.Compile(node.Left); err != nil || stopped {
			return err, stopped
		}

		indexValueType := c.lastCompiledType

		if err, stopped := c.Compile(node.Index); err != nil || stopped {
			return err, stopped
		}

		indexValueType, err := c.indexResult(indexValueType, c.lastCompiledType, false, node.Token.Pos)
		if err != nil {
			return err, false
		}
		c.emit(indexValueType, code.OpIndex)
	case *ast.IndexAssignExpression:
		if err, stopped := c.Compile(node.Value); err != nil || stopped {
			return err, stopped
		}
		assignedType := c.lastCompiledType

		if err, stopped := c.Compile(node.Left); err != nil || stopped {
			return err, stopped
		}
		collectionType := c.lastCompiledType

		// if value is an identifier, check if it is mutable
		ident, ok := node.Left.(*ast.Identifier)
		if ok {
			symbol, ok := c.symbolTable.Resolve(ident.Value)
			if !ok {
				return newSharkError(exception.SharkErrorIdentifierNotFound, ident.Value,
					"Make sure the variable is defined before using it",
					exception.NewSharkErrorCause("Variable not found for index assignment", node.Token.Pos),
				), false
			}
			if !symbol.VariadicType && !symbol.Mutable {
				return newSharkError(exception.SharkErrorImmutableValue, ident.Value,
					"Add the 'mut' keyword before the variable name to make it mutable, or use the 'var' keyword to declare the variable",
					exception.NewSharkErrorCause("Cannot reassign value to a constant", node.Token.Pos),
				), false
			}
		}

		if err, stopped := c.Compile(node.Index); err != nil || stopped {
			return err, stopped
		}
		elementType, err := c.indexResult(collectionType, c.lastCompiledType, true, node.Token.Pos)
		if err != nil {
			return err, false
		}
		if !compatibleReturnType(elementType, assignedType) {
			return typeCheckError(node.Token.Pos, fmt.Sprintf("Expected indexed value type '%s', got '%s'", typeName(elementType), typeName(assignedType)), assignedType), false
		}
		c.emit(collectionType, code.OpIndexAssign)
	case *ast.FunctionLiteral:
		c.enterScope()
		numDefaults := 0
		isOptionalsActive := false
		var paramTypes []types.ISharkType
		seenParameters := make(map[string]bool)
		for _, param := range node.Parameters {
			if param.Token.Type == token.THIS {
				return structError(param.Token.Pos, "'this' is a reserved keyword, not a parameter name"), false
			}
			if seenParameters[param.Value] {
				return newSharkError(exception.SharkErrorDuplicateIdentifier, param.Value,
					"Give each parameter a unique name",
					exception.NewSharkErrorCause("Duplicate parameter", param.Token.Pos),
				), false
			}
			seenParameters[param.Value] = true
			if param.DefaultValue != nil {
				isOptionalsActive = true
				numDefaults++
				if err, stopped := c.compileStructContext(*param.DefaultValue, c.resolveType(param.DefinedType)); err != nil || stopped {
					return err, stopped
				}
				paramType := param.DefinedType
				if paramType == nil {
					paramType = types.TSharkOptional{Type: c.lastCompiledType}
				}
				if _, ok := paramType.(types.TSharkOptional); !ok {
					paramType = types.TSharkOptional{Type: paramType}
				}
				paramType = c.resolveStructReferences(paramType)
				resolvedParamType := c.resolveType(paramType)
				if resolvedParamType != nil && !c.expressionCompatible(resolvedParamType, c.lastCompiledType, *param.DefaultValue) {
					return newSharkError(exception.SharkErrorTypeMismatch, c.lastCompiledType.SharkTypeString(),
						"Check the type of the default value",
						exception.NewSharkErrorCause(fmt.Sprintf("Cannot assign type '%s' to type '%s'", c.lastCompiledType.SharkTypeString(), resolvedParamType.SharkTypeString()), (*param.DefaultValue).TokenPos()),
					), false
				}
				symbol := c.symbolTable.Define(param.Value, param.Mutable, param.IsVariadic, paramType, &param.Token.Pos)
				c.emit(paramType, code.OpSetLocalDefault, symbol.Index)
				paramTypes = append(paramTypes, paramType)
			} else {
				paramType := param.DefinedType
				if paramType == nil {
					paramType = types.TSharkAny{}
				}
				paramType = c.resolveStructReferences(paramType)
				if paramType.Is(types.TSharkOptional{}) {
					return newSharkError(exception.SharkErrorTypeSyntax, param.Value,
						"Optional parameter without default value",
						exception.NewSharkErrorCause("Optional parameters must be given a default value using '=`.", param.Token.Pos),
					), false
				}
				c.symbolTable.Define(param.Value, param.Mutable, param.IsVariadic, paramType, &param.Token.Pos)
				paramTypes = append(paramTypes, paramType)
			}
			if isOptionalsActive && param.DefaultValue == nil {
				return newSharkError(exception.SharkErrorOptionalParameter, param.Value,
					"Move this parameter before the optional parameters",
					exception.NewSharkErrorCause("Non-optional parameter after optional parameter", param.Token.Pos),
				), false
			}
		}
		var returnType types.ISharkType
		if node.DefinedType != nil && node.DefinedType.Is(types.TSharkFuncType{}) && node.DefinedType.(*types.TSharkFuncType).ReturnT != nil {
			returnType = node.DefinedType.(*types.TSharkFuncType).ReturnT
		} else {
			returnType = types.TSharkAny{}
		}
		c.scopes[c.scopeIndex].returnExpected = c.resolveType(returnType)
		funcType := types.TSharkFuncType{ArgsList: paramTypes, ReturnT: c.resolveStructReferences(returnType)}
		c.symbolTable.DefineFunctionName(node.Name, funcType, &node.Token.Pos)

		if err, stopped := c.Compile(node.Body); err != nil || stopped {
			return err, stopped
		}

		if c.lastInstructionIs(code.OpPop) {
			if err := c.checkExpressionReturn(lastBlockExpression(node.Body), c.lastCompiledType, node.Token.Pos); err != nil {
				return err, false
			}
			c.replaceLastPopWithReturn()
		}
		if !c.lastInstructionIs(code.OpReturnValue) {
			if err := c.checkReturnContract(types.TSharkNull{}, node.Token.Pos); err != nil {
				return err, false
			}
			c.emit(c.lastCompiledType, code.OpReturn)
		}
		freeSymbols := c.symbolTable.FreeSymbols
		NumLocals := c.symbolTable.numDefinitions
		instructions := c.leaveScope()

		for _, s := range freeSymbols {
			c.loadSymbol(s)
		}

		compiledFn := &object.CompiledFunction{
			Instructions:  instructions,
			NumLocals:     NumLocals,
			NumParameters: len(node.Parameters),
			NumDefaults:   numDefaults,
			ObjType:       funcType,
		}
		c.emit(funcType, code.OpClosure, c.addConstant(compiledFn), len(freeSymbols))
	case *ast.ReturnStatement:
		if c.scopeIndex == 0 {
			return newSharkError(exception.SharkErrorTopLeverReturn, nil,
				"Use 'exit(0);' instead",
				exception.NewSharkErrorCause("Unexpected return statement in main scope", node.Token.Pos),
			), false
		}
		if err, stopped := c.compileStructContext(node.ReturnValue, c.scopes[c.scopeIndex].returnExpected); err != nil || stopped {
			return err, stopped
		}

		if err := c.checkExpressionReturn(node.ReturnValue, c.lastCompiledType, node.Token.Pos); err != nil {
			return err, false
		}
		c.emit(c.lastCompiledType, code.OpReturnValue)
	case *ast.TypeDefinition:
		if _, exists := c.lookupStruct(node.Name); exists {
			return structError(node.Token.Pos, "Type already defined: "+node.Name), false
		}
		c.registerCustomType(node.Name, node.BaseType)
	case *ast.CallExpression:
		if ident, ok := node.Function.(*ast.Identifier); ok {
			if def, ok := c.lookupStruct(ident.Value); ok {
				if len(node.Arguments) != 1 {
					return structError(node.Token.Pos, "Struct constructor expects one brace literal or struct value"), false
				}
				if err, stopped := c.compileStructContext(node.Arguments[0], def.Schema); err != nil || stopped {
					return err, stopped
				}
				if !compatibleReturnType(def.Schema, c.lastCompiledType) {
					return structError(node.Token.Pos, "Incompatible struct constructor value"), false
				}
				return nil, false
			}
			if customType, ok := c.lookupCustomType(ident.Value); ok {
				// This is a type cast to a custom type
				if len(node.Arguments) != 1 {
					return newSharkError(exception.SharkErrorArgumentCount, nil,
						"Type casting requires exactly one argument",
						exception.NewSharkErrorCause(fmt.Sprintf("Expected 1 argument for type cast, but got %d", len(node.Arguments)), node.Token.Pos),
					), false
				}

				// Compile the value to be cast
				if err, stopped := c.Compile(node.Arguments[0]); err != nil || stopped {
					return err, stopped
				}

				// Check if the value's type is compatible with the custom type's enclosed type
				valueType := c.lastCompiledType
				if !customType.Enclosed.Is(valueType) {
					return newSharkError(exception.SharkErrorTypeMismatch, valueType.SharkTypeString(),
						"The value cannot be cast to this custom type",
						exception.NewSharkErrorCause(fmt.Sprintf("Cannot cast type '%s' to '%s' which has base type '%s'",
							valueType.SharkTypeString(), customType.Name, customType.Enclosed.SharkTypeString()), node.Token.Pos),
					), false
				}

				// Update the last compiled type to the custom type
				c.lastCompiledType = customType
				return nil, false
			}
		}

		if err, stopped := c.Compile(node.Function); err != nil || stopped {
			return err, stopped
		}
		if c.operandKind(c.lastCompiledType) == unknownOperand {
			for _, arg := range node.Arguments {
				if err, stopped := c.Compile(arg); err != nil || stopped {
					return err, stopped
				}
			}
			c.emit(types.TSharkAny{}, code.OpCall, len(node.Arguments))
			return nil, false
		}
		funcType := c.operandType(c.lastCompiledType)
		funcType, ok := funcType.(types.TSharkFuncType)
		if !ok {
			return newSharkError(exception.SharkErrorNotCallable, nil,
				"Check the function call",
				exception.NewSharkErrorCause(fmt.Sprintf("Cannot call type '%s'", c.lastCompiledType.SharkTypeString()), node.Token.Pos),
			), false
		}

		if f := funcType.(types.TSharkFuncType); f.ArgsList == nil && f.ReturnT == nil {
			for _, arg := range node.Arguments {
				if err, stopped := c.Compile(arg); err != nil || stopped {
					return err, stopped
				}
			}
			c.emit(types.TSharkAny{}, code.OpCall, len(node.Arguments))
			return nil, false
		}
		optionalCount := 0

		for _, arg := range funcType.(types.TSharkFuncType).ArgsList {
			if arg.Is(types.TSharkOptional{}) {
				optionalCount++
			}
		}

		isMultipleArgs := len(funcType.(types.TSharkFuncType).ArgsList) == 1 && funcType.(types.TSharkFuncType).ArgsList[0].Is(types.TSharkSpread{})

		if !isMultipleArgs && (len(node.Arguments) < len(funcType.(types.TSharkFuncType).ArgsList)-optionalCount || len(node.Arguments) > len(funcType.(types.TSharkFuncType).ArgsList)) {
			return newSharkError(exception.SharkErrorArgumentCount, nil,
				"Check the number of arguments",
				exception.NewSharkErrorCause(fmt.Sprintf("Expected %d arguments, but got %d", len(funcType.(types.TSharkFuncType).ArgsList), len(node.Arguments)), node.Token.Pos),
			), false
		}

		for i, arg := range node.Arguments {
			if len(funcType.(types.TSharkFuncType).ArgsList) == 1 && funcType.(types.TSharkFuncType).ArgsList[0].Is(types.TSharkSpread{}) {
				i = 0
			}
			argType := funcType.(types.TSharkFuncType).ArgsList[i]
			if err, stopped := c.compileStructContext(arg, c.resolveType(argType)); err != nil || stopped {
				return err, stopped
			}
			if !c.expressionCompatible(c.resolveType(argType), c.lastCompiledType, arg) {
				return newSharkError(exception.SharkErrorTypeMismatch, c.lastCompiledType.SharkTypeString(),
					"Check the type of the argument",
					exception.NewSharkErrorCause(fmt.Sprintf("Expected type '%s' for argument %d, but got type '%s'.", argType.SharkTypeString(), i+1, c.lastCompiledType.SharkTypeString()), arg.TokenPos()),
				), false
			}
		}

		returnType := funcType.(types.TSharkFuncType).ReturnT
		if returnType == nil {
			returnType = types.TSharkAny{}
		}
		c.emit(returnType, code.OpCall, len(node.Arguments))
	}

	return nil, false
}

func (c *Compiler) replaceLastPopWithReturn() {
	lastPos := c.scopes[c.scopeIndex].lastInstruction.position

	c.replaceInstruction(lastPos, code.Make(code.OpReturnValue))

	c.scopes[c.scopeIndex].lastInstruction.opcode = code.OpReturnValue
}

func (c *Compiler) Bytecode() *bytecode.Bytecode {
	return &bytecode.Bytecode{
		Instructions: c.currentInstructions(),
		Constants:    c.constants,
	}
}

func (c *Compiler) enterScope() {
	scope := CompilationScope{
		instructions:        code.Instructions{},
		lastInstruction:     EmittedInstruction{},
		previousInstruction: EmittedInstruction{},
	}

	c.scopes = append(c.scopes, scope)
	c.scopeIndex++
	c.symbolTable = NewEnclosedSymbolTable(c.symbolTable)
}

func (c *Compiler) leaveScope() code.Instructions {
	instructions := c.currentInstructions()
	c.scopes = c.scopes[:len(c.scopes)-1]
	c.scopeIndex--
	currentSymbolTable := *c.symbolTable
	currentSymbolTable.Outer = nil
	c.symbolTable = c.symbolTable.Outer
	c.symbolTable.Inner = &currentSymbolTable

	return instructions
}

func (c *Compiler) GetSymbolTable() *SymbolTable {
	return c.symbolTable
}

func (c *Compiler) addConstant(obj object.Object) int {
	// TODO: Add detection for duplicate constants for functions and closures
	if layout, ok := obj.(*object.StructLayout); ok {
		for i, constant := range c.constants {
			if existing, ok := constant.(*object.StructLayout); ok && reflect.DeepEqual(existing, layout) {
				return i
			}
		}
	} else if !obj.Type().Is(types.TSharkFuncType{}) && !obj.Type().Is(types.TSharkClosure{}) {
		for i, constant := range c.constants {

			if _, layout := constant.(*object.StructLayout); layout {
				continue
			}
			if constant.Type().Is(obj.Type()) && constant.Inspect() == obj.Inspect() {
				return i
			}
		}
	}
	c.constants = append(c.constants, obj)

	return len(c.constants) - 1
}

func (c *Compiler) emit(sharkType types.ISharkType, op code.Opcode, operands ...int) int {
	ins := code.Make(op, operands...)
	pos := c.addInstruction(ins)

	c.setLastInstruction(op, pos)
	c.lastCompiledType = sharkType

	return pos
}

func (c *Compiler) setLastInstruction(op code.Opcode, pos int) {
	previous := c.scopes[c.scopeIndex].lastInstruction
	last := EmittedInstruction{opcode: op, position: pos}
	c.scopes[c.scopeIndex].previousInstruction = previous
	c.scopes[c.scopeIndex].lastInstruction = last
}

func (c *Compiler) addInstruction(ins []byte) int {
	posNewInstruction := len(c.currentInstructions())
	updatedInstructions := append(c.currentInstructions(), ins...)
	c.scopes[c.scopeIndex].instructions = updatedInstructions

	return posNewInstruction
}

func (c *Compiler) lastInstructionIs(op code.Opcode) bool {
	if len(c.currentInstructions()) == 0 {
		return false
	}

	return c.scopes[c.scopeIndex].lastInstruction.opcode == op
}

func (c *Compiler) removeLastPop() {
	last := c.scopes[c.scopeIndex].lastInstruction
	previous := c.scopes[c.scopeIndex].previousInstruction
	oldInstructions := c.currentInstructions()
	newInstructions := oldInstructions[:last.position]
	c.scopes[c.scopeIndex].instructions = newInstructions
	c.scopes[c.scopeIndex].lastInstruction = previous
}

func (c *Compiler) replaceInstruction(pos int, newInstruction []byte) {
	ins := c.currentInstructions()

	for i := 0; i < len(newInstruction); i++ {
		ins[pos+i] = newInstruction[i]
	}
}

func (c *Compiler) changeOperand(opPos, operand int) {
	op := code.Opcode(c.currentInstructions()[opPos])
	newInstruction := code.Make(op, operand)
	c.replaceInstruction(opPos, newInstruction)
}

func (c *Compiler) loadSymbol(s Symbol) {
	switch s.Scope {
	case GlobalScope:
		c.emit(s.ObjType, code.OpGetGlobal, s.Index)
	case LocalScope:
		c.emit(s.ObjType, code.OpGetLocal, s.Index)
	case BuiltinScope:
		c.emit(s.ObjType, code.OpGetBuiltin, s.Index)
	case FreeScope:
		c.emit(s.ObjType, code.OpGetFree, s.Index)
	case FunctionScope:
		c.emit(s.ObjType, code.OpCurrentClosure)
	}
}

func (c *Compiler) registerCustomType(name string, baseType types.ISharkType) {
	c.customTypes[name] = types.TSharkCustom{
		Name:     name,
		Enclosed: baseType,
	}
}

func (c *Compiler) lookupCustomType(name string) (types.TSharkCustom, bool) {
	customType, ok := c.customTypes[name]
	return customType, ok
}

func (c *Compiler) resolveType(sharkType types.ISharkType) types.ISharkType {
	sharkType = c.resolveStructReferences(sharkType)
	if customType, ok := sharkType.(types.TSharkCustom); ok {
		if resolvedType, ok := c.lookupCustomType(customType.Name); ok {
			return resolvedType
		}
		// Handle error: custom type not found
		// return newSharkError(exception.SharkErrorTypeNotFound, customType.Name,
		// 	"Make sure the type is defined before using it",
		// 	exception.NewSharkErrorCause(fmt.Sprintf("Custom type '%s' is not defined", customType.Name), token.Position{}),
		// ), false
	}
	return sharkType
}

func newSharkError(code exception.SharkErrorCode, param interface{}, helpMsg string, cause ...exception.SharkErrorCause) *exception.SharkError {
	var err exception.SharkError
	if param == nil {
		err = *exception.NewSharkError(exception.SharkErrorTypeCompiler, code)
	} else {
		err = *exception.NewSharkError(exception.SharkErrorTypeCompiler, code, param)
	}

	if helpMsg != "" {
		err.SetHelpMsg(helpMsg)
	}

	for _, c := range cause {
		err.AddCause(c)
	}

	return &err
}
