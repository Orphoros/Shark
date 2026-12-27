package compiler

import (
	"fmt"
	"shark/ast"
	"shark/exception"
	"shark/token"
	"shark/types"
)

// A zero kind represents an unknown runtime type, not a new Shark type.
type operandKind uint8

const (
	unknownOperand operandKind = iota
	integerOperand
	doubleOperand
	booleanOperand
	stringOperand
	otherOperand
)

func (c *Compiler) operandType(t types.ISharkType) types.ISharkType {
	// Bound the walk even for malformed or cyclic custom type definitions.
	for depth := 0; depth < 64; depth++ {
		switch v := c.resolveType(t).(type) {
		case types.TSharkCustom:
			t = v.Enclosed
		case types.TSharkOptional:
			t = v.Type
		case types.TSharkVariadic:
			t = v.Enclosed
		default:
			return t
		}
	}
	return nil
}

// Keep the declared identity separate from the underlying operand kind.
func (c *Compiler) customOperandType(t types.ISharkType) (types.TSharkCustom, bool) {
	for depth := 0; depth < 64; depth++ {
		switch v := c.resolveType(t).(type) {
		case types.TSharkCustom:
			return v, true
		case types.TSharkOptional:
			t = v.Type
		case types.TSharkVariadic:
			t = v.Enclosed
		default:
			return types.TSharkCustom{}, false
		}
	}
	return types.TSharkCustom{}, false
}

func (c *Compiler) operandKind(t types.ISharkType) operandKind {
	switch c.operandType(t).(type) {
	case nil, types.TSharkAny:
		return unknownOperand
	case types.TSharkI64:
		return integerOperand
	case types.TSharkDouble:
		return doubleOperand
	case types.TSharkBool:
		return booleanOperand
	case types.TSharkString:
		return stringOperand
	default:
		return otherOperand
	}
}

func typeName(t types.ISharkType) string {
	if t == nil {
		return "any"
	}
	return t.SharkTypeString()
}

type binarySignature struct {
	left, right operandKind
	result      types.ISharkType
}

// Register legal operand pairs here; the compiler and tests use the same rules.
// The runtime remains authoritative for values whose types are not known.
var binaryTypeRules = func() map[string][]binarySignature {
	numeric := []binarySignature{
		{integerOperand, integerOperand, types.TSharkI64{}},
		{integerOperand, doubleOperand, types.TSharkDouble{}},
		{doubleOperand, integerOperand, types.TSharkDouble{}},
		{doubleOperand, doubleOperand, types.TSharkDouble{}},
	}
	comparison := []binarySignature{
		{integerOperand, integerOperand, types.TSharkBool{}},
		{integerOperand, doubleOperand, types.TSharkBool{}},
		{doubleOperand, integerOperand, types.TSharkBool{}},
		{doubleOperand, doubleOperand, types.TSharkBool{}},
	}
	equality := append(append([]binarySignature(nil), comparison...),
		binarySignature{booleanOperand, booleanOperand, types.TSharkBool{}},
		binarySignature{stringOperand, stringOperand, types.TSharkBool{}})
	logic := []binarySignature{{booleanOperand, booleanOperand, types.TSharkBool{}}}
	return map[string][]binarySignature{
		"+": append(append([]binarySignature(nil), numeric...), binarySignature{stringOperand, stringOperand, types.TSharkString{}}),
		"-": numeric, "*": numeric, "/": numeric, "**": numeric,
		"<": comparison, "<=": comparison, ">": comparison, ">=": comparison,
		"==": equality, "!=": equality, "&&": logic, "||": logic,
		"..": {{integerOperand, integerOperand, types.TSharkArray{Collection: types.TSharkI64{}}}},
	}
}()

func (c *Compiler) binaryResult(op string, left, right types.ISharkType, pos token.Position) (types.ISharkType, *exception.SharkError) {
	rules, ok := binaryTypeRules[op]
	if !ok {
		return nil, newSharkError(exception.SharkErrorUnknownOperator, op, "", exception.NewSharkErrorCause("Unknown binary operator", pos))
	}
	leftCustom, leftIsCustom := c.customOperandType(left)
	rightCustom, rightIsCustom := c.customOperandType(right)
	if (leftIsCustom || rightIsCustom) && (!leftIsCustom || !rightIsCustom || leftCustom.Name != rightCustom.Name) {
		return nil, typeCheckError(pos, fmt.Sprintf("Operator '%s' requires matching custom types, got '%s' and '%s'", op, typeName(left), typeName(right)), right)
	}
	l, r := c.operandKind(left), c.operandKind(right)
	var result types.ISharkType
	for _, rule := range rules {
		if (l == unknownOperand || l == rule.left) && (r == unknownOperand || r == rule.right) {
			if result == nil {
				result = rule.result
			} else if typeName(result) != typeName(rule.result) {
				result = types.TSharkAny{}
			}
		}
	}
	if result == nil {
		return nil, typeCheckError(pos, fmt.Sprintf("Operator '%s' cannot be applied to '%s' and '%s'", op, typeName(left), typeName(right)), right)
	}
	if leftIsCustom {
		switch op {
		case "+", "-", "*", "/", "**":
			return leftCustom, nil
		}
	}
	return result, nil
}

func typeCheckError(pos token.Position, message string, actual types.ISharkType) *exception.SharkError {
	return newSharkError(exception.SharkErrorTypeMismatch, typeName(actual), "Use operands with compatible types", exception.NewSharkErrorCause(message, pos))
}

func (c *Compiler) unaryResult(op string, t types.ISharkType, pos token.Position) (types.ISharkType, *exception.SharkError) {
	k := c.operandKind(t)
	switch op {
	case "!": // Shark uses truthiness, including for non-booleans.
		return types.TSharkBool{}, nil
	case "-", "++", "--":
		if k == integerOperand || k == doubleOperand || k == unknownOperand {
			if k == unknownOperand {
				return types.TSharkAny{}, nil
			}
			if custom, ok := c.customOperandType(t); ok {
				return custom, nil
			}
			return c.operandType(t), nil
		}
	case "...":
		if k == stringOperand || k == unknownOperand {
			return types.TSharkArray{Collection: types.TSharkString{}}, nil
		}
	}
	return nil, typeCheckError(pos, fmt.Sprintf("Operator '%s' cannot be applied to '%s'", op, typeName(t)), t)
}

func symbolValueType(s Symbol) types.ISharkType {
	if s.VariadicType {
		return types.TSharkAny{}
	}
	return s.ObjType
}

func (c *Compiler) checkHashKey(t types.ISharkType, pos token.Position) *exception.SharkError {
	switch c.operandKind(t) {
	case unknownOperand, integerOperand, booleanOperand, stringOperand:
		return nil
	default:
		return typeCheckError(pos, fmt.Sprintf("Type '%s' cannot be used as a hash key", typeName(t)), t)
	}
}

func (c *Compiler) indexResult(collection, index types.ISharkType, write bool, pos token.Position) (types.ISharkType, *exception.SharkError) {
	collection = c.operandType(collection)
	var result types.ISharkType
	switch v := collection.(type) {
	case nil, types.TSharkAny:
		return types.TSharkAny{}, nil
	case types.TSharkHashMap:
		if err := c.checkHashKey(index, pos); err != nil {
			return nil, err
		}
		if write && !compatibleReturnType(v.Indexes, index) {
			return nil, typeCheckError(pos, fmt.Sprintf("Expected hash key type '%s', got '%s'", typeName(v.Indexes), typeName(index)), index)
		}
		result = v.Collects
	case types.TSharkArray, types.TSharkTuple, types.TSharkString:
		k := c.operandKind(index)
		if k != integerOperand && k != unknownOperand {
			return nil, typeCheckError(pos, "Array, tuple and string indexes must be i64", index)
		}
		switch v := collection.(type) {
		case types.TSharkArray:
			result = v.Collection
		case types.TSharkString:
			if write {
				return nil, typeCheckError(pos, "Strings do not support index assignment", collection)
			}
			result = types.TSharkString{}
		case types.TSharkTuple:
			if write {
				return nil, typeCheckError(pos, "Tuples do not support index assignment", collection)
			}
			result = types.TSharkAny{}
		}
	default:
		return nil, typeCheckError(pos, fmt.Sprintf("Type '%s' is not indexable", typeName(collection)), collection)
	}
	if result == nil {
		result = types.TSharkAny{}
	}
	return result, nil
}

// Keep known branch alternatives for direct conditional expressions, even when
// their common inferred type is any. Returning branches do not fall through.
func lastBlockExpression(block *ast.BlockStatement) ast.Expression {
	if block == nil || len(block.Statements) == 0 {
		return nil
	}
	if stmt, ok := block.Statements[len(block.Statements)-1].(*ast.ExpressionStatement); ok {
		return stmt.Expression
	}
	return nil
}

func (c *Compiler) expressionTypes(expr ast.Expression, actual types.ISharkType) []types.ISharkType {
	if conditional, ok := expr.(*ast.IfExpression); ok {
		if alternatives, found := c.conditionalTypes[conditional]; found {
			return alternatives
		}
	}
	return []types.ISharkType{actual}
}

func (c *Compiler) rememberConditionalTypes(expr *ast.IfExpression, consequence, alternative types.ISharkType, consequenceReturns, alternativeReturns bool) {
	if c.conditionalTypes == nil {
		c.conditionalTypes = make(map[*ast.IfExpression][]types.ISharkType)
	}
	var result []types.ISharkType
	if !consequenceReturns {
		result = append(result, c.expressionTypes(lastBlockExpression(expr.Consequence), consequence)...)
	}
	if !alternativeReturns {
		result = append(result, c.expressionTypes(lastBlockExpression(expr.Alternative), alternative)...)
	}
	c.conditionalTypes[expr] = result
}

func (c *Compiler) expressionCompatible(expected, actual types.ISharkType, expr ast.Expression) bool {
	for _, alternative := range c.expressionTypes(expr, actual) {
		if !compatibleReturnType(expected, alternative) {
			return false
		}
	}
	return true
}

func (c *Compiler) checkExpressionReturn(expr ast.Expression, actual types.ISharkType, pos token.Position) *exception.SharkError {
	for _, alternative := range c.expressionTypes(expr, actual) {
		if err := c.checkReturnContract(alternative, pos); err != nil {
			return err
		}
	}
	return nil
}

// Check all statically known alternatives of direct conditional operands.
func (c *Compiler) binaryExpressionResult(op string, left, right ast.Expression, leftType, rightType types.ISharkType, pos token.Position) (types.ISharkType, *exception.SharkError) {
	var result types.ISharkType
	for _, l := range c.expressionTypes(left, leftType) {
		for _, r := range c.expressionTypes(right, rightType) {
			t, err := c.binaryResult(op, l, r, pos)
			if err != nil {
				return nil, err
			}
			if result == nil {
				result = t
			} else if typeName(result) != typeName(t) {
				result = types.TSharkAny{}
			}
		}
	}
	if result == nil {
		result = types.TSharkAny{}
	}
	return result, nil
}
