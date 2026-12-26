package vm

import (
	"fmt"
	"math"
	"shark/code"
	"shark/object"
)

// Only scalar values are safe to memoize. The key uses their complete values,
// not a potentially colliding hash. Mutable collections never enter the cache.
func cacheScalarKey(value object.Object) (string, bool) {
	switch v := value.(type) {
	case *object.Double:
		if v != nil {
			return fmt.Sprintf("d:%016x", math.Float64bits(v.Value)), true
		}
	case *object.Int64:
		if v != nil {
			return fmt.Sprintf("i:%d", v.Value), true
		}
	case *object.Boolean:
		if v != nil {
			return fmt.Sprintf("b:%t", v.Value), true
		}
	case *object.String:
		if v != nil {
			return fmt.Sprintf("s:%q", v.Value), true
		}
	}
	return "", false
}

// Conservative, fail-closed memoization policy. A function may use scalar
// constants, private locals and its own closure for recursion. It cannot read
// external state, obtain arbitrary callees or construct/return shared objects.
// This keeps the existing recursive Fibonacci optimization without memoizing
// impure calls. Future opcodes must be reviewed before being added here.
func (vm *VM) canMemoizeClosure(cl *object.Closure) bool {
	if cl == nil || cl.Fn == nil || len(cl.Free) != 0 {
		return false
	}
	ins := cl.Fn.Instructions
	if len(ins) == 0 {
		return false
	}
	for ip := 0; ip < len(ins); {
		op := code.Opcode(ins[ip])
		def, err := code.Lookup(ins[ip])
		if err != nil {
			return false
		}
		width := 0
		for _, w := range def.OperandWidths {
			width += w
		}
		if width > len(ins)-ip-1 {
			return false
		}
		switch op {
		case code.OpConstant:
			idx := int(code.ReadUint16(ins[ip+1:]))
			if idx >= len(vm.constants) {
				return false
			}
			if _, ok := cacheScalarKey(vm.constants[idx]); !ok {
				return false
			}
		case code.OpAdd, code.OpSub, code.OpMul, code.OpDiv, code.OpPower,
			code.OpTrue, code.OpFalse, code.OpNull, code.OpPop,
			code.OpEqual, code.OpNotEqual, code.OpGreaterThan, code.OpGreaterThanEqual,
			code.OpLessThan, code.OpLessThanEqual, code.OpAnd, code.OpOr, code.OpBang, code.OpMinus,
			code.OpJump, code.OpJumpNotTruthy, code.OpReturn, code.OpReturnValue,
			code.OpGetLocal, code.OpSetLocal, code.OpSetLocalDefault,
			code.OpIncrementLocal, code.OpDecrementLocal, code.OpCurrentClosure, code.OpCall:
			// Only the current closure can be called: arguments/constants are scalar,
			// and the allowlist cannot introduce any other function or builtin.
		default:
			return false
		}
		ip += 1 + width
	}
	return true
}
