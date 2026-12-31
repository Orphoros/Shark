package vm

import (
	"fmt"
	"shark/code"
	"shark/exception"
	"shark/object"
)

// A runtime diagnostic rather than a host panic for invalid instruction data.
// Uses an existing error code to avoid renumbering Shark's public diagnostics.
func invalidInstruction(ip int, reason string) *exception.SharkError {
	return &exception.SharkError{ErrCode: exception.SharkErrorUnknownOperator, ErrType: exception.SharkErrorTypeRuntime,
		ErrMsg: fmt.Sprintf("invalid bytecode at offset %d: %s", ip, reason)}
}

// Validate operands and stack requirements before executing the instruction.
// Locals are reserved below the operand stack and must not be popped by code.
func (vm *VM) validateInstruction(ins code.Instructions, ip int) *exception.SharkError {
	bad := func(reason string) *exception.SharkError { return invalidInstruction(ip, reason) }
	if ip < 0 || ip >= len(ins) {
		return bad("instruction pointer out of bounds")
	}
	def, err := code.Lookup(ins[ip])
	if err != nil {
		return bad(err.Error())
	}
	width := 0
	for _, w := range def.OperandWidths {
		width += w
	}
	if width > len(ins)-ip-1 {
		return bad("truncated operands")
	}
	var operand int
	if len(def.OperandWidths) != 0 {
		if def.OperandWidths[0] == 2 {
			operand = int(code.ReadUint16(ins[ip+1:]))
		} else {
			operand = int(code.ReadUint8(ins[ip+1:]))
		}
	}
	frame := vm.currentFrame()
	floor := frame.basePointer + frame.cl.Fn.NumLocals
	if floor < 0 || vm.sp < floor || vm.sp > len(vm.stack) {
		return bad("invalid operand stack position")
	}
	need := 0
	op := code.Opcode(ins[ip])
	switch op {
	case code.OpStruct:
		need = operand
		index := int(code.ReadUint16(ins[ip+3:]))
		if index >= len(vm.constants) {
			return bad("struct layout constant out of bounds")
		}
		if layout, ok := vm.constants[index].(*object.StructLayout); !ok || layout == nil {
			return bad("invalid struct layout constant")
		}
	case code.OpGetField, code.OpSetField:
		need = 1
		if op == code.OpSetField {
			need = 2
		}
		if operand >= len(vm.constants) {
			return bad("field name constant out of bounds")
		}
		if name, ok := vm.constants[operand].(*object.String); !ok || name == nil {
			return bad("invalid field name constant")
		}
	case code.OpConstant, code.OpClosure:
		if operand >= len(vm.constants) || vm.constants[operand] == nil {
			return bad("constant index out of bounds or uninitialized")
		}
		if op == code.OpClosure {
			fn, ok := vm.constants[operand].(*object.CompiledFunction)
			if !ok || fn == nil {
				return bad("closure constant is not a function")
			}
			need = int(code.ReadUint8(ins[ip+3:]))
		}
	case code.OpGetGlobal, code.OpSetGlobal, code.OpIncrementGlobal, code.OpDecrementGlobal:
		if operand >= len(vm.globals) {
			return bad("global index out of bounds")
		}
		if op == code.OpSetGlobal {
			need = 1
		} else if vm.globals[operand] == nil {
			return bad("uninitialized global")
		}
	case code.OpGetLocal, code.OpSetLocal, code.OpSetLocalDefault, code.OpIncrementLocal, code.OpDecrementLocal:
		if operand >= frame.cl.Fn.NumLocals {
			return bad("local index out of bounds")
		}
		if op == code.OpSetLocal || op == code.OpSetLocalDefault {
			need = 1
		} else if vm.stack[frame.basePointer+operand] == nil {
			return bad("uninitialized local")
		}
	case code.OpGetFree:
		if operand >= len(frame.cl.Free) || frame.cl.Free[operand] == nil {
			return bad("free variable index out of bounds or uninitialized")
		}
	case code.OpGetBuiltin:
		if operand >= len(object.Builtins) {
			return bad("builtin index out of bounds")
		}
	case code.OpJump, code.OpJumpNotTruthy:
		if operand > len(ins) {
			return bad("jump out of bounds")
		}
		if op == code.OpJumpNotTruthy {
			need = 1
		}
	case code.OpPop, code.OpBang, code.OpMinus, code.OpSpread, code.OpTupleDeconstruct:
		need = 1
	case code.OpAdd, code.OpSub, code.OpMul, code.OpDiv, code.OpPower,
		code.OpEqual, code.OpNotEqual, code.OpGreaterThan, code.OpGreaterThanEqual,
		code.OpLessThan, code.OpLessThanEqual, code.OpAnd, code.OpOr, code.OpIndex, code.OpRange:
		need = 2
	case code.OpIndexAssign:
		need = 3
	case code.OpArray, code.OpTuple, code.OpHash:
		need = operand
		if op == code.OpHash && need%2 != 0 {
			return bad("odd hash element count")
		}
	case code.OpCall:
		need = operand + 1
	case code.OpReturn, code.OpReturnValue:
		if vm.framesIndex == 1 {
			return newSharkError(exception.SharkErrorTopLeverReturn)
		}
		if op == code.OpReturnValue {
			need = 1
		}
	}
	if need > vm.sp-floor {
		return bad("operand stack underflow")
	}
	for i := vm.sp - need; i < vm.sp; i++ {
		if vm.stack[i] == nil {
			return bad("uninitialized operand")
		}
	}
	return nil
}

// Inclusive, eagerly materialized ranges need a bounded size. Unsigned
// subtraction gives the correct distance even across the signed boundary.
// The count is checked before addition, conversion, or allocation.
const maxRangeElements = 1 << 20

func buildRange(start, end int64) (*object.Array, *exception.SharkError) {
	distance := uint64(end) - uint64(start)
	step := int64(1)
	if start > end {
		distance = uint64(start) - uint64(end)
		step = -1
	}
	if distance >= maxRangeElements {
		return nil, newSharkError(exception.SharkErrorVMStackOverflow)
	}
	elements := make([]object.Object, int(distance)+1)
	value := start
	for i := range elements {
		elements[i] = &object.Int64{Value: value}
		if i+1 < len(elements) {
			value += step
		}
	}
	return &object.Array{Elements: elements}, nil
}
