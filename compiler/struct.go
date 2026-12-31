package compiler

import (
	"fmt"
	"shark/ast"
	"shark/code"
	"shark/exception"
	"shark/object"
	"shark/token"
	"shark/types"
	"sort"
)

type structDefinition struct {
	Schema    types.TSharkStruct
	Defaults  map[string]string // field -> inaccessible compiler-generated closure binding
	Receivers map[string]int    // field -> free slot of the lexical receiver
}

func structError(pos token.Position, message string) *exception.SharkError {
	return typeCheckError(pos, message, types.TSharkAny{})
}

func (c *Compiler) lookupStruct(name string) (structDefinition, bool) {
	for s := c.symbolTable; s != nil; s = s.Outer {
		if def, ok := s.structs[name]; ok {
			return def, true
		}
	}
	return structDefinition{}, false
}

// Resolve only the new structural types inside compound annotations. Do not alter the nominal behavior of existing custom types.
func (c *Compiler) resolveStructReferences(t types.ISharkType) types.ISharkType {
	switch v := t.(type) {
	case types.TSharkCustom:
		if def, ok := c.lookupStruct(v.Name); ok {
			return def.Schema
		}
	case types.TSharkOptional:
		v.Type = c.resolveStructReferences(v.Type)
		return v
	case types.TSharkArray:
		v.Collection = c.resolveStructReferences(v.Collection)
		return v
	case types.TSharkHashMap:
		v.Indexes = c.resolveStructReferences(v.Indexes)
		v.Collects = c.resolveStructReferences(v.Collects)
		return v
	case types.TSharkTuple:
		if v.Collection != nil {
			v.Collection = append([]types.ISharkType{}, v.Collection...)
			for i := range v.Collection {
				v.Collection[i] = c.resolveStructReferences(v.Collection[i])
			}
		}
		return v
	case types.TSharkFuncType:
		v.ReturnT = c.resolveStructReferences(v.ReturnT)
		if v.ArgsList != nil {
			v.ArgsList = append([]types.ISharkType{}, v.ArgsList...)
			for i := range v.ArgsList {
				v.ArgsList[i] = c.resolveStructReferences(v.ArgsList[i])
			}
		}
		return v
	}
	return t
}

// Reject unknown types anywhere inside a field annotation.
func (c *Compiler) knownStructFieldType(t types.ISharkType) bool {
	switch v := t.(type) {
	case types.TSharkCustom:
		_, ok := c.lookupCustomType(v.Name)
		return ok
	case types.TSharkArray:
		return c.knownStructFieldType(v.Collection)
	case types.TSharkOptional:
		return c.knownStructFieldType(v.Type)
	case types.TSharkHashMap:
		return c.knownStructFieldType(v.Indexes) && c.knownStructFieldType(v.Collects)
	case types.TSharkTuple:
		for _, child := range v.Collection {
			if !c.knownStructFieldType(child) {
				return false
			}
		}
	case types.TSharkFuncType:
		for _, child := range v.ArgsList {
			if !c.knownStructFieldType(child) {
				return false
			}
		}
		return c.knownStructFieldType(v.ReturnT)
	}
	return true
}

func (c *Compiler) CompileForMember(node ast.Node, pos token.Position) (Symbol, bool) {
	c.memberPosition = &pos
	defer func() { c.memberPosition = nil }()
	c.memberSymbol = Symbol{}
	_, _ = c.Compile(node)
	return c.memberSymbol, c.memberSymbol.ObjType != nil
}

func (c *Compiler) recordMember(pos token.Position, f types.TSharkStructField) {
	if c.memberPosition != nil && *c.memberPosition == pos {
		c.memberSymbol = Symbol{Name: f.Name, Scope: MemberScope, Mutable: f.Mutable, ObjType: f.Type, Pos: f.SourcePosition()}
	}
}

func (c *Compiler) compileStructDefinition(node *ast.StructDefinition) (*exception.SharkError, bool) {
	if _, ok := c.lookupStruct(node.Name); ok {
		return structError(node.TokenPos(), "Duplicate struct type: "+node.Name), false
	}
	if _, ok := c.lookupCustomType(node.Name); ok {
		return structError(node.TokenPos(), "Duplicate type: "+node.Name), false
	}
	def := structDefinition{Schema: types.TSharkStruct{Alias: node.Name, Fields: make([]types.TSharkStructField, 0, len(node.Fields))}, Defaults: make(map[string]string), Receivers: make(map[string]int)}
	names := make(map[string]bool)
	for _, field := range node.Fields {
		if names[field.Name] {
			return structError(field.Token.Pos, "Duplicate struct field: "+field.Name), false
		}
		names[field.Name] = true
		if field.Optional && field.Default == nil {
			return structError(field.Token.Pos, "Optional struct field requires a default: "+field.Name), false
		}
		typ := c.resolveType(field.Type)
		if !c.knownStructFieldType(typ) {
			return structError(field.Token.Pos, "Unknown field type: "+typeName(typ)), false
		}
		f := types.TSharkStructField{Name: field.Name, Mutable: field.Mutable, Optional: field.Optional || (field.Default != nil && !field.Mutable), Infer: typ == nil}
		f.SetType(typ)
		if c.memberPosition != nil {
			f.SetSourcePosition(field.Token.Pos)
			c.recordMember(field.Token.Pos, f)
			if *c.memberPosition == field.Token.Pos {
				saved := c.upToPos
				c.upToPos = nil
				defer func() { c.upToPos = saved }()
			}
		}
		def.Schema.Fields = append(def.Schema.Fields, f)
	}
	order := make([]int, 0, len(node.Fields))
	for i, field := range node.Fields {
		if _, method := field.Default.(*ast.FunctionLiteral); !method {
			order = append(order, i)
		}
	}
	for i, field := range node.Fields {
		if method, ok := field.Default.(*ast.FunctionLiteral); ok {
			order = append(order, i)
			if def.Schema.Fields[i].Infer {
				def.Schema.Fields[i].SetType(c.structMethodSignature(method))
			}
		}
	}
	for _, i := range order {
		field := node.Fields[i]
		f := &def.Schema.Fields[i]
		typ := f.Type
		if f.Infer {
			typ = nil
		}
		if field.Default != nil {
			// Compile a default factory closure in the declaration's lexical scope. This checks even unused defaults and produces a fresh value whenever omitted.
			savedType := c.lastCompiledType
			savedInner := c.symbolTable.Inner
			c.enterScope()
			c.symbolTable.structDefaultScope = true
			// A direct function default may capture the instance. Its factory gets a temporary null argument, replaced in the returned closure by OpStruct before any user code can invoke that closure.
			_, method := field.Default.(*ast.FunctionLiteral)
			if method {
				receiver := def.Schema
				receiver.Fields = append([]types.TSharkStructField(nil), receiver.Fields...)
				c.symbolTable.Define(structReceiverName, false, false, receiver, nil)
			}
			err, stopped := c.compileStructContext(field.Default, typ)
			actual := c.lastCompiledType
			if err == nil && !stopped && typ != nil && !c.expressionCompatible(typ, actual, field.Default) {
				err = structError(field.Token.Pos, fmt.Sprintf("Default for %s has type %s, expected %s", field.Name, typeName(actual), typeName(typ)))
			}
			if err != nil || stopped {
				c.leaveScope()
				c.symbolTable.Inner = savedInner
				c.lastCompiledType = savedType
				return err, stopped
			}
			if typ == nil {
				typ = actual
			}
			receiverSlot := -1
			if method && c.symbolTable.Inner != nil {
				// leaveScope retains the directly compiled function's symbol table. Nested lambdas capture this transitively through it.
				for slot, symbol := range c.symbolTable.Inner.FreeSymbols {
					if symbol.Name == structReceiverName {
						receiverSlot = slot
						break
					}
				}
			}
			if _, nested := typ.(types.TSharkStruct); nested {
				if concrete, ok := actual.(types.TSharkStruct); ok {
					typ = concrete
				}
			}
			c.emit(actual, code.OpReturnValue)
			free := c.symbolTable.FreeSymbols
			locals := c.symbolTable.numDefinitions
			instructions := c.leaveScope()
			c.symbolTable.Inner = savedInner
			// Only omittable fields need a runtime default. The other defaults are checked above, but never silently substitute required values.
			if f.Optional && !f.Mutable {
				for _, symbol := range free {
					c.loadSymbol(symbol)
				}
				fnType := types.TSharkFuncType{ArgsList: []types.ISharkType{}, ReturnT: typ}
				params := 0
				if receiverSlot >= 0 {
					params = 1
					fnType.ArgsList = []types.ISharkType{types.TSharkNull{}}
					def.Receivers[field.Name] = receiverSlot
				}
				fn := &object.CompiledFunction{Instructions: instructions, NumLocals: locals, NumParameters: params, ObjType: fnType}
				c.emit(fnType, code.OpClosure, c.addConstant(fn), len(free))
				hidden := "$struct:" + node.Name + ":" + field.Name
				symbol := c.symbolTable.Define(hidden, false, false, fnType, nil)
				if symbol.Scope == GlobalScope {
					c.emit(fnType, code.OpSetGlobal, symbol.Index)
				} else {
					c.emit(fnType, code.OpSetLocal, symbol.Index)
				}
				def.Defaults[field.Name] = hidden
			}
			c.lastCompiledType = savedType
		}
		f.Infer = typ == nil
		f.SetType(typ)
		c.recordMember(field.Token.Pos, *f)
	}
	if c.symbolTable.structs == nil {
		c.symbolTable.structs = make(map[string]structDefinition)
	}
	c.symbolTable.structs[node.Name] = def
	return nil, false
}

func (c *Compiler) compileStructContext(value ast.Expression, expected types.ISharkType) (*exception.SharkError, bool) {
	if opt, ok := expected.(types.TSharkOptional); ok {
		expected = opt.Type
	}
	if schema, ok := expected.(types.TSharkStruct); ok {
		switch value.(type) {
		case *ast.HashLiteral, *ast.StructLiteral:
			return c.compileStructLiteral(value, schema)
		}
	}
	return c.Compile(value)
}

type structInitializer struct {
	index int
	value ast.Expression
}

func (c *Compiler) compileStructLiteral(node ast.Expression, schema types.TSharkStruct) (*exception.SharkError, bool) {
	schema.Fields = append([]types.TSharkStructField{}, schema.Fields...)
	seen := make([]bool, len(schema.Fields))
	initializers := make([]structInitializer, 0, len(schema.Fields))
	switch lit := node.(type) {
	case *ast.StructLiteral:
		if len(lit.Values) > len(schema.Fields) {
			return structError(node.TokenPos(), "Too many positional struct fields"), false
		}
		for i, value := range lit.Values {
			initializers = append(initializers, structInitializer{i, value})
			seen[i] = true
		}
	case *ast.HashLiteral:
		keys := make([]ast.Expression, 0, len(lit.Pairs))
		for key := range lit.Pairs {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool {
			a, b := keys[i].TokenPos(), keys[j].TokenPos()
			if a.Line != b.Line {
				return a.Line < b.Line
			}
			return a.ColFrom < b.ColFrom
		})
		for _, key := range keys {
			ident, ok := key.(*ast.Identifier)
			if !ok {
				return structError(key.TokenPos(), "Named struct fields must be identifiers"), false
			}
			i := schema.FieldIndex(ident.Value)
			if i < 0 {
				return structError(key.TokenPos(), "Unknown struct field: "+ident.Value), false
			}
			if seen[i] {
				return structError(key.TokenPos(), "Duplicate initializer: "+ident.Value), false
			}
			seen[i] = true
			initializers = append(initializers, structInitializer{i, lit.Pairs[key]})
		}
	}
	for i, f := range schema.Fields {
		if !seen[i] && (!f.Optional || f.Mutable) {
			return structError(node.TokenPos(), "Missing required struct field: "+f.Name), false
		}
	}
	if len(schema.Fields) > 65535 {
		return structError(node.TokenPos(), "Too many struct fields"), false
	}
	order := make([]int, 0, len(schema.Fields))
	for _, init := range initializers {
		f := &schema.Fields[init.index]
		if err, stopped := c.compileStructContext(init.value, f.Type); err != nil || stopped {
			return err, stopped
		}
		if f.Infer {
			f.SetType(c.lastCompiledType)
			f.Infer = false
		} else if !c.expressionCompatible(f.Type, c.lastCompiledType, init.value) {
			return structError(init.value.TokenPos(), fmt.Sprintf("Field %s expects %s, got %s", f.Name, f.TypeName, typeName(c.lastCompiledType))), false
		}
		if _, nested := f.Type.(types.TSharkStruct); nested {
			if concrete, ok := c.lastCompiledType.(types.TSharkStruct); ok {
				f.SetType(concrete)
			}
		}
		order = append(order, init.index)
	}
	def, _ := c.lookupStruct(schema.Alias)
	var receivers map[int]int
	for i, f := range schema.Fields {
		if seen[i] {
			continue
		}
		hidden, ok := def.Defaults[f.Name]
		if !ok {
			return structError(node.TokenPos(), "Default unavailable for struct field: "+f.Name), false
		}
		symbol, ok := c.symbolTable.Resolve(hidden)
		if !ok {
			return structError(node.TokenPos(), "Default is out of scope: "+f.Name), false
		}
		c.loadSymbol(symbol)
		if slot, bound := def.Receivers[f.Name]; bound {
			c.emit(types.TSharkNull{}, code.OpNull)
			c.emit(f.Type, code.OpCall, 1)
			if receivers == nil {
				receivers = make(map[int]int)
			}
			receivers[i] = slot
		} else {
			c.emit(f.Type, code.OpCall, 0)
		}
		order = append(order, i)
	}
	index := c.addConstant(object.NewStructLayout(schema, order, receivers))
	if index > 65535 {
		return structError(node.TokenPos(), "Too many constants for struct layout"), false
	}
	c.emit(schema, code.OpStruct, len(schema.Fields), index)
	return nil, false
}

func (c *Compiler) compileStructMember(member *ast.MemberExpression, value ast.Expression) (*exception.SharkError, bool) {
	if receiver, ok := member.Left.(*ast.ThisExpression); ok {
		if err, stopped := c.compileThis(receiver, true); err != nil || stopped {
			return err, stopped
		}
	} else if err, stopped := c.Compile(member.Left); err != nil || stopped {
		return err, stopped
	}
	receiverType := c.lastCompiledType
	fieldType := types.ISharkType(types.TSharkAny{})
	if schema, ok := c.operandType(receiverType).(types.TSharkStruct); ok {
		i := schema.FieldIndex(member.Field.Literal)
		if i < 0 {
			return structError(member.Field.Pos, "Unknown struct field: "+member.Field.Literal), false
		}
		f := schema.Fields[i]
		if f.Type != nil {
			fieldType = f.Type
		}
		c.recordMember(member.Field.Pos, f)
		if value != nil && !f.Mutable {
			return newSharkError(exception.SharkErrorImmutableValue, f.Name, "Declare the field with mut to allow assignment", exception.NewSharkErrorCause("Cannot reassign immutable struct field", member.Field.Pos)), false
		}
	} else if c.operandKind(receiverType) != unknownOperand {
		return structError(member.TokenPos(), "Member access requires a struct, got "+typeName(receiverType)), false
	}
	name := c.addConstant(&object.String{Value: member.Field.Literal})
	if name > 65535 {
		return structError(member.Field.Pos, "Too many constants for field access"), false
	}
	if value == nil {
		c.emit(fieldType, code.OpGetField, name)
		return nil, false
	}
	if err, stopped := c.compileStructContext(value, fieldType); err != nil || stopped {
		return err, stopped
	}
	if !c.expressionCompatible(fieldType, c.lastCompiledType, value) {
		return structError(value.TokenPos(), "Incompatible assignment to field "+member.Field.Literal+": expected "+typeName(fieldType)+", got "+typeName(c.lastCompiledType)), false
	}
	c.emit(fieldType, code.OpSetField, name)
	return nil, false
}

// The parameter list and explicit return type are known even before a sibling or recursive method body has been compiled.
// Inferred parameter defaults are conservatively any until the normal compiler checks them.
func (c *Compiler) structMethodSignature(method *ast.FunctionLiteral) types.TSharkFuncType {
	signature := types.TSharkFuncType{ArgsList: make([]types.ISharkType, 0, len(method.Parameters)), ReturnT: types.TSharkAny{}}
	if annotation, ok := method.DefinedType.(*types.TSharkFuncType); ok && annotation.ReturnT != nil {
		signature.ReturnT = c.resolveStructReferences(annotation.ReturnT)
	}
	for _, param := range method.Parameters {
		typ := c.resolveStructReferences(param.DefinedType)
		if typ == nil {
			typ = types.TSharkAny{}
		}
		if param.DefaultValue != nil {
			if _, optional := typ.(types.TSharkOptional); !optional {
				typ = types.TSharkOptional{Type: typ}
			}
		}
		signature.ArgsList = append(signature.ArgsList, typ)
	}
	return signature
}

// Not a legal source identifier, even inside a method.
const structReceiverName = "$struct:this"

func (c *Compiler) compileThis(node *ast.ThisExpression, member bool) (*exception.SharkError, bool) {
	for table := c.symbolTable; table != nil; table = table.Outer {
		if !table.structDefaultScope {
			continue
		}
		// A new struct's ordinary default cannot accidentally borrow the receiver of an enclosing struct method.
		if _, ok := table.store[structReceiverName]; !ok {
			break
		}
		symbol, ok := c.symbolTable.Resolve(structReceiverName)
		if !ok {
			break
		}
		c.loadSymbol(symbol)
		if member {
			c.lastCompiledType = symbol.ObjType
		} else {
			// A standalone self value can escape. Do not embed the provisional self schema in a recursively defined type.
			c.lastCompiledType = types.TSharkAny{}
		}
		return nil, false
	}
	return structError(node.TokenPos(), "'this' is only available in a struct's function default"), false
}
