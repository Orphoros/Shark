package compiler

import (
	"fmt"
	"shark/code"
	"shark/exception"
	"shark/token"
	"shark/types"
)

// Reject known incompatible types, without rejecting programs whose result is not inferred.
// Function types can themselves contain such unknown return/parameter types.
func compatibleReturnType(expected, actual types.ISharkType) bool {
	if expected == nil || actual == nil {
		return true
	}
	switch actual := actual.(type) {
	case types.TSharkAny, types.TSharkVariadic:
		return true
	case types.TSharkOptional:
		return compatibleReturnType(expected, actual.Type)
	}
	if _, ok := expected.(types.TSharkAny); ok {
		return true
	}
	switch want := expected.(type) {
	case types.TSharkFuncType:
		got, ok := actual.(types.TSharkFuncType)
		if !ok {
			return false
		}
		if want.ArgsList == nil && want.ReturnT == nil {
			return true
		}
		if len(want.ArgsList) != len(got.ArgsList) {
			return false
		}
		for i := range want.ArgsList {
			_, wantOptional := want.ArgsList[i].(types.TSharkOptional)
			_, gotOptional := got.ArgsList[i].(types.TSharkOptional)
			if wantOptional != gotOptional || !compatibleReturnType(want.ArgsList[i], got.ArgsList[i]) {
				return false
			}
		}
		return compatibleReturnType(want.ReturnT, got.ReturnT)
	case types.TSharkArray:
		got, ok := actual.(types.TSharkArray)
		return ok && compatibleReturnType(want.Collection, got.Collection)
	case types.TSharkOptional:
		return compatibleReturnType(want.Type, actual)
	case types.TSharkSpread:
		return compatibleReturnType(want.Type, actual)
	case types.TSharkHashMap:
		got, ok := actual.(types.TSharkHashMap)
		return ok && compatibleReturnType(want.Indexes, got.Indexes) && compatibleReturnType(want.Collects, got.Collects)
	case types.TSharkTuple:
		got, ok := actual.(types.TSharkTuple)
		if !ok {
			return false
		}
		if want.Collection == nil || got.Collection == nil {
			return true
		}
		if len(want.Collection) != len(got.Collection) {
			return false
		}
		for i := range want.Collection {
			if !compatibleReturnType(want.Collection[i], got.Collection[i]) {
				return false
			}
		}
		return true
	case types.TSharkCustom:
		got, ok := actual.(types.TSharkCustom)
		return ok && want.Name == got.Name && compatibleReturnType(want.Enclosed, got.Enclosed)
	}
	return expected.Is(actual)
}

func (c *Compiler) checkReturnContract(actual types.ISharkType, pos token.Position) *exception.SharkError {
	expected := c.scopes[c.scopeIndex].returnExpected
	if compatibleReturnType(expected, actual) {
		return nil
	}
	return newSharkError(exception.SharkErrorTypeMismatch, actual.SharkTypeString(),
		"Return a value compatible with the declared function return type",
		exception.NewSharkErrorCause(fmt.Sprintf("expected return type '%s', got '%s'", expected.SharkTypeString(), actual.SharkTypeString()), pos))
}

// A branch that falls through must leave one value for its enclosing expression.
func (c *Compiler) finishConditionalBranch(empty bool) (types.ISharkType, bool) {
	if !empty && c.lastInstructionIs(code.OpPop) {
		c.removeLastPop()
		return c.lastCompiledType, false
	}
	if !empty && (c.lastInstructionIs(code.OpReturnValue) || c.lastInstructionIs(code.OpReturn)) {
		return c.lastCompiledType, true
	}
	c.emit(types.TSharkNull{}, code.OpNull)
	return types.TSharkNull{}, false
}
