package vm

import (
	"fmt"
	"shark/code"
	"shark/exception"
	"shark/object"
	"shark/types"
	"strings"
)

func (vm *VM) executeStruct(op code.Opcode, ins code.Instructions, ip int) *exception.SharkError {
	bad := func(message string) *exception.SharkError { return invalidInstruction(ip, message) }
	operand := int(code.ReadUint16(ins[ip+1:]))
	if op == code.OpStruct {
		layoutIndex := int(code.ReadUint16(ins[ip+3:]))
		layout, ok := vm.constants[layoutIndex].(*object.StructLayout)
		if !ok || layout == nil {
			return bad("invalid struct layout constant")
		}
		if len(layout.Schema.Fields) != operand || len(layout.Order) != operand {
			return bad("struct layout size mismatch")
		}
		seenNames := make(map[string]bool, operand)
		seenSlots := make([]bool, operand)
		values := make([]object.Object, operand)
		for _, f := range layout.Schema.Fields {
			if f.Name == "" || f.TypeName == "" || f.Identity == "" || seenNames[f.Name] {
				return bad("invalid struct field schema")
			}
			seenNames[f.Name] = true
		}
		for i, slot := range layout.Order {
			if slot < 0 || slot >= operand || seenSlots[slot] {
				return bad("invalid struct field permutation")
			}
			seenSlots[slot] = true
			value := vm.stack[vm.sp-operand+i]
			if !structRuntimeCompatible(layout.Schema.Fields[slot], value) {
				return bad("incompatible value for struct field " + layout.Schema.Fields[slot].Name)
			}
			values[slot] = value
		}
		for i := vm.sp - operand; i < vm.sp; i++ {
			vm.stack[i] = nil
		}
		vm.sp -= operand
		vm.currentFrame().ip += 4
		receiver := &object.Struct{Schema: layout.Schema, Values: values}
		for field, slot := range layout.Receivers {
			if field < 0 || field >= len(values) || !layout.Schema.Fields[field].Optional || layout.Schema.Fields[field].Mutable {
				return bad("invalid struct receiver field")
			}
			closure, ok := values[field].(*object.Closure)
			if !ok || closure == nil || closure.Fn == nil || slot < 0 || slot >= len(closure.Free) || closure.Free[slot] != Null {
				return bad("invalid struct receiver capture")
			}
			bound := *closure
			bound.Free = append([]object.Object(nil), closure.Free...)
			bound.Free[slot] = receiver
			values[field] = &bound
		}
		return vm.push(receiver)
	}
	name := vm.constants[operand].(*object.String).Value
	var value object.Object
	if op == code.OpSetField {
		value = vm.pop()
	}
	receiver, ok := vm.pop().(*object.Struct)
	if !ok || receiver == nil {
		return bad("member access on non-struct value")
	}
	i := receiver.Schema.FieldIndex(name)
	if i < 0 || i >= len(receiver.Values) {
		return bad("unknown struct field: " + name)
	}
	if op == code.OpSetField {
		field := receiver.Schema.Fields[i]
		if !field.Mutable {
			return bad("immutable struct field: " + name)
		}
		if !structRuntimeCompatible(field, value) {
			return bad(fmt.Sprintf("field %s expects %s", name, field.TypeName))
		}
		receiver.Values[i] = value
	} else {
		value = receiver.Values[i]
	}
	if value == nil {
		return bad("uninitialized struct field")
	}
	vm.currentFrame().ip += 2
	return vm.push(value)
}

// Dynamic values are checked at the runtime boundary for primitive fields.
// Compound or nominal compatibility is checked by the compiler.
// Runtime objects do not retain all static annotations (e.g. custom aliases).
func structRuntimeCompatible(field types.TSharkStructField, value object.Object) bool {
	if value == nil {
		return false
	}
	if strings.HasPrefix(field.TypeName, "struct<") {
		got, ok := value.(*object.Struct)
		return ok && got != nil && types.SharkDisplayType(got.Schema) == field.Identity
	}
	switch field.TypeName {
	case "i64":
		_, ok := value.(*object.Int64)
		return ok
	case "double":
		_, ok := value.(*object.Double)
		return ok
	case "bool":
		_, ok := value.(*object.Boolean)
		return ok
	case "string":
		_, ok := value.(*object.String)
		return ok
	default:
		return true
	}
}
