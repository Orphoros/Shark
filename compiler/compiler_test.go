package compiler

import (
	"bytes"
	"fmt"
	"reflect"
	"shark/ast"
	"shark/code"
	"shark/exception"
	"shark/lexer"
	"shark/object"
	"shark/parser"
	"shark/types"
	"testing"
)

type compilerTestCase struct {
	input                string
	expectedConstants    []interface{}
	expectedInstructions []code.Instructions
}

func TestIntegerArithmetic(t *testing.T) {
	t.Run("should compile integer arithmetic", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "1 + 2",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpAdd),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "1; 2",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpPop),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "2 / 1",
				expectedConstants: []interface{}{2, 1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpDiv),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "50 / 2 * 2 + 10 - 5",
				expectedConstants: []interface{}{50, 2, 10, 5},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpDiv),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpMul),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpAdd),
					code.Make(code.OpConstant, 3),
					code.Make(code.OpSub),
					code.Make(code.OpPop),
				},
			},
			{
				input: "-50",

				expectedConstants: []interface{}{50},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpMinus),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "5 ** 2",
				expectedConstants: []interface{}{5, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpPower),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestConstantsPool(t *testing.T) {
	t.Run("should reuse same constants", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "1 + 1",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 0),
					code.Make(code.OpAdd),
					code.Make(code.OpPop),
				},
			},
			{
				input:             `let a = "Hello World"; let b = "Hello World";`,
				expectedConstants: []interface{}{"Hello World"},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 1),
				},
			},
		}

		runCompilerTests(t, tests)

	})
}

func TestBooleanExpressions(t *testing.T) {
	t.Run("should compile boolean expressions", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "true",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpTrue),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "false",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpFalse),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "1 > 2",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpGreaterThan),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "1 < 2",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpLessThan),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "1 >= 2",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpGreaterThanEqual),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "1 <= 2",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpLessThanEqual),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "1 == 2",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpEqual),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "1 != 2",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpNotEqual),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "true == false",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpTrue),
					code.Make(code.OpFalse),
					code.Make(code.OpEqual),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "true != false",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpTrue),
					code.Make(code.OpFalse),
					code.Make(code.OpNotEqual),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "true && false",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpTrue),
					code.Make(code.OpTrue),
					code.Make(code.OpAnd),
					code.Make(code.OpJumpNotTruthy, 12),
					code.Make(code.OpFalse),
					code.Make(code.OpTrue),
					code.Make(code.OpAnd),
					code.Make(code.OpJump, 13),
					code.Make(code.OpFalse),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "true || false",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpTrue),
					code.Make(code.OpFalse),
					code.Make(code.OpOr),
					code.Make(code.OpJumpNotTruthy, 10),
					code.Make(code.OpTrue),
					code.Make(code.OpJump, 13),
					code.Make(code.OpFalse),
					code.Make(code.OpFalse),
					code.Make(code.OpOr),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "!true",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpTrue),
					code.Make(code.OpBang),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestConditionals(t *testing.T) {
	t.Run("should compile conditionals", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "if (true) { 10 }; 3333",
				expectedConstants: []interface{}{10, 3333},
				expectedInstructions: []code.Instructions{
					// 0000
					code.Make(code.OpTrue),
					// 0001
					code.Make(code.OpJumpNotTruthy, 10),
					// 0004
					code.Make(code.OpConstant, 0),
					// 0007
					code.Make(code.OpJump, 11),
					// 0010
					code.Make(code.OpNull),
					// 0011
					code.Make(code.OpPop),
					// 0012
					code.Make(code.OpConstant, 1),
					// 0015
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})

	t.Run("should compile conditionals with nulls", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "if (true) { }",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					// 0000
					code.Make(code.OpTrue),
					// 0001
					code.Make(code.OpJumpNotTruthy, 8),
					// 0004
					code.Make(code.OpNull),
					// 0005
					code.Make(code.OpJump, 9),
					// 0008
					code.Make(code.OpNull),
					// 0009
					code.Make(code.OpPop),
				},
			},
			{
				input:             "if (false) { } else { }",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					// 0000
					code.Make(code.OpFalse),
					// 0001
					code.Make(code.OpJumpNotTruthy, 8),
					// 0004
					code.Make(code.OpNull),
					// 0005
					code.Make(code.OpJump, 9),
					// 0008
					code.Make(code.OpNull),
					// 0009
					code.Make(code.OpPop),
				},
			},
			{
				input:             "if (true) { let a = 1; }",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					// 0000
					code.Make(code.OpTrue),
					// 0001
					code.Make(code.OpJumpNotTruthy, 14),
					// 0004
					code.Make(code.OpConstant, 0),
					// 0007
					code.Make(code.OpSetGlobal, 0),
					// 0010
					code.Make(code.OpNull),
					// 0011
					code.Make(code.OpJump, 15),
					// 0014
					code.Make(code.OpNull),
					// 0015
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestWhileStatement(t *testing.T) {
	t.Run("should compile while statements", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "if (true) { let a = 1; }",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					// 0000
					code.Make(code.OpTrue),
					// 0001
					code.Make(code.OpJumpNotTruthy, 14),
					// 0004
					code.Make(code.OpConstant, 0),
					// 0007
					code.Make(code.OpSetGlobal, 0),
					// 0010
					code.Make(code.OpNull),
					// 0011
					code.Make(code.OpJump, 15),
					// 0014
					code.Make(code.OpNull),
					// 0015
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut a = 1; while (a < 10) { a++; }",
				expectedConstants: []interface{}{1, 10},
				expectedInstructions: []code.Instructions{
					// 0000
					code.Make(code.OpConstant, 0),
					// 0003
					code.Make(code.OpSetGlobal, 0),
					// 0006
					code.Make(code.OpGetGlobal, 0),
					// 0009
					code.Make(code.OpConstant, 1),
					// 0012
					code.Make(code.OpLessThan),
					// 0013
					code.Make(code.OpJumpNotTruthy, 26),
					// 0016
					code.Make(code.OpGetGlobal, 0),
					// 0019
					code.Make(code.OpIncrementGlobal, 0),
					// 0022
					code.Make(code.OpPop),
					// 0023
					code.Make(code.OpJump, 6),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestGlobalLetStatements(t *testing.T) {
	t.Run("should compile global let statements", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "let one = 1; let two = 2;",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpSetGlobal, 1),
				},
			},
			{
				input:             "let one = 1; one;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let one = 1; let two = one; two;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpSetGlobal, 1),
					code.Make(code.OpGetGlobal, 1),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})

	t.Run("should compile global let statements with reassign", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "let mut points = 1; points = 2;",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut a = 1; let mut b = 2; let x = a = b = 3;",
				expectedConstants: []interface{}{1, 2, 3},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpSetGlobal, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpSetGlobal, 1),
					code.Make(code.OpGetGlobal, 1),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpSetGlobal, 2),
				},
			},
			{
				input:             "let mut a = 1; a += 2;",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpAdd),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut a = 1; a -= 2;",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpSub),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut a = 1; a *= 2;",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpMul),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut a = 1; a /= 2;",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpDiv),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})

	t.Run("should compile let statement scopes", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: `
					let num = 55;
					() => { num }
				`,
				expectedConstants: []interface{}{
					55,
					[]code.Instructions{
						code.Make(code.OpGetGlobal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: `
					() => {
						let num = 55;
						num
					}
				`,
				expectedConstants: []interface{}{
					55,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: `
					() => {
						let a = 55;
						let b = 77;
						a + b
					}
				`,
				expectedConstants: []interface{}{
					55,
					77,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpConstant, 1),
						code.Make(code.OpSetLocal, 1),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpGetLocal, 1),
						code.Make(code.OpAdd),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 2, 0),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestVariablePostfix(t *testing.T) {
	t.Run("should compile variable postfix expressions", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "let mut one = 1; one++;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpIncrementGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut one = 1; one--;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpDecrementGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut one = 1; let two = one++;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpIncrementGlobal, 0),
					code.Make(code.OpSetGlobal, 1),
				},
			},
			{
				input: "let a = () => { let mut b = 1; b++; };",
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpIncrementLocal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 0),
				},
			},
			{
				input: "let mut a = 1; let b = () => { a++; };",
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpGetGlobal, 0),
						code.Make(code.OpIncrementGlobal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 1),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestVariablePrefix(t *testing.T) {
	t.Run("should compile variable prefix expressions", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "let mut one = 1; ++one;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpIncrementGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut one = 1; --one;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpDecrementGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             `let t = "hello"; ...t;`,
				expectedConstants: []interface{}{"hello"},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpSpread),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "let mut one = 1; let two = ++one;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpIncrementGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpSetGlobal, 1),
				},
			},
			{
				input:             "let mut one = 1; let two = --one;",
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpDecrementGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpSetGlobal, 1),
				},
			},
			{
				input: "let a = () => { let mut b = 1; ++b; };",
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpIncrementLocal, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 0),
				},
			},
			{
				input: "let a = () => { let mut b = 1; --b; };",
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpDecrementLocal, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 0),
				},
			},
			{
				input: "let mut a = 1; let b = () => { ++a; };",
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpIncrementGlobal, 0),
						code.Make(code.OpGetGlobal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 1),
				},
			},
			{
				input: "let mut a = 1; let b = () => { --a; };",
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpDecrementGlobal, 0),
						code.Make(code.OpGetGlobal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 1),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestStringExpressions(t *testing.T) {
	t.Run("should compile string expressions", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             `"shark"`,
				expectedConstants: []interface{}{"shark"},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             `"sha" + "rk"`,
				expectedConstants: []interface{}{"sha", "rk"},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpAdd),
					code.Make(code.OpPop),
				},
			},
		}
		runCompilerTests(t, tests)
	})
}

func TestArrayLiterals(t *testing.T) {
	t.Run("should compile array literals", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "[]",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpArray, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "[1, 2, 3]",
				expectedConstants: []interface{}{1, 2, 3},

				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpArray, 3),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "[1 + 2, 3 - 4, 5 * 6]",
				expectedConstants: []interface{}{1, 2, 3, 4, 5, 6},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpAdd),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpConstant, 3),
					code.Make(code.OpSub),
					code.Make(code.OpConstant, 4),
					code.Make(code.OpConstant, 5),
					code.Make(code.OpMul),
					code.Make(code.OpArray, 3),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestTupleLiterals(t *testing.T) {
	t.Run("should compile tuple literals", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "(1, 2)",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpTuple, 2),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "(1 + 2, 3 - 4, 5 * 6)",
				expectedConstants: []interface{}{1, 2, 3, 4, 5, 6},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpAdd),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpConstant, 3),
					code.Make(code.OpSub),
					code.Make(code.OpConstant, 4),
					code.Make(code.OpConstant, 5),
					code.Make(code.OpMul),
					code.Make(code.OpTuple, 3),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestTupleDeconstructExpressions(t *testing.T) {
	t.Run("should compile tuple deconstruct expressions", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "let (a, b) = (1, 2);",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpTuple, 2),
					code.Make(code.OpTupleDeconstruct, 2),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpSetGlobal, 1),
				},
			},
			{
				input:             "let (a, b, c) = (1, 2, 3);",
				expectedConstants: []interface{}{1, 2, 3},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpTuple, 3),
					code.Make(code.OpTupleDeconstruct, 3),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpSetGlobal, 1),
					code.Make(code.OpSetGlobal, 2),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestRangeOperator(t *testing.T) {
	t.Run("should spread incrementing numbers as range", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "1..10",
				expectedConstants: []interface{}{1, 10},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpRange),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestHashLiterals(t *testing.T) {
	t.Run("should compile hash literals", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "{}",
				expectedConstants: []interface{}{},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpHash, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input:             `{1: 2, 3: 4, 5: 6}`,
				expectedConstants: []interface{}{1, 2, 3, 4, 5, 6},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpConstant, 3),
					code.Make(code.OpConstant, 4),
					code.Make(code.OpConstant, 5),
					code.Make(code.OpHash, 6),
					code.Make(code.OpPop),
				},
			},
			{
				input:             `{1: 2 + 3, 4: 5 * 6}`,
				expectedConstants: []interface{}{1, 2, 3, 4, 5, 6},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpAdd),
					code.Make(code.OpConstant, 3),
					code.Make(code.OpConstant, 4),
					code.Make(code.OpConstant, 5),
					code.Make(code.OpMul),
					code.Make(code.OpHash, 4),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestIndexExpressions(t *testing.T) {
	t.Run("should compile index expressions", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "[1, 2, 3][1 + 1]",
				expectedConstants: []interface{}{1, 2, 3},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpArray, 3),
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 0),
					code.Make(code.OpAdd),
					code.Make(code.OpIndex),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "{1: 2}[2 - 1]",
				expectedConstants: []interface{}{1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpHash, 2),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSub),
					code.Make(code.OpIndex),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})

	t.Run("should compile index reassign expressions", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input:             "[1, 2, 3][1] = 10",
				expectedConstants: []interface{}{10, 1, 2, 3},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpConstant, 3),
					code.Make(code.OpArray, 3),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpIndexAssign),
					code.Make(code.OpPop),
				},
			},
			{
				input:             "{1: 2}[1] = 10",
				expectedConstants: []interface{}{10, 1, 2},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpHash, 2),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpIndexAssign),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestFunction(t *testing.T) {
	t.Run("should compile function literals", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: "() => { return 5 + 10}",
				expectedConstants: []interface{}{
					5,
					10,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpConstant, 1),
						code.Make(code.OpAdd),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 2, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: "() => { 5 + 10 }",
				expectedConstants: []interface{}{
					5,
					10,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpConstant, 1),
						code.Make(code.OpAdd),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 2, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: "() => { 1; 2 }",
				expectedConstants: []interface{}{
					1,
					2,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpPop),
						code.Make(code.OpConstant, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 2, 0),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestFunctionWithoutReturnValue(t *testing.T) {
	t.Run("should compile function literals without return value", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: "() => {}",
				expectedConstants: []interface{}{
					[]code.Instructions{
						code.Make(code.OpReturn),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 0, 0),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestFunctionCalls(t *testing.T) {
	t.Run("should compile function calls", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: "() => { 24 }()",
				expectedConstants: []interface{}{
					24,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpCall, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: "let a = () => { 24 }; a();",
				expectedConstants: []interface{}{
					24,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpCall, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: "let oneArg = (b) => { b }; oneArg(24)",
				expectedConstants: []interface{}{
					[]code.Instructions{
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpReturnValue),
					},
					24,
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 0, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpCall, 1),
					code.Make(code.OpPop),
				},
			},
			{
				input: "let manyArg = (c, d, e) => { c; d; e; }; manyArg(24, 25, 26)",
				expectedConstants: []interface{}{
					[]code.Instructions{
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpPop),
						code.Make(code.OpGetLocal, 1),
						code.Make(code.OpPop),
						code.Make(code.OpGetLocal, 2),
						code.Make(code.OpReturnValue),
					},
					24,
					25,
					26,
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 0, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpConstant, 3),
					code.Make(code.OpCall, 3),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})

	t.Run("should compile function calls with default arguments", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: "let manyArg = (a = 1) => { a }",
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocalDefault, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 0),
				},
			},
			{
				input: "let x = [7, 8, 9, 10]; let manyArg = (a = 1, b = 2) => { let f = 7; a; b; }; manyArg()",
				expectedConstants: []interface{}{
					7,
					8,
					9,
					10,
					1,
					2,
					[]code.Instructions{
						code.Make(code.OpConstant, 4),
						code.Make(code.OpSetLocalDefault, 0),
						code.Make(code.OpConstant, 5),
						code.Make(code.OpSetLocalDefault, 1),
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocal, 2),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpPop),
						code.Make(code.OpGetLocal, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpConstant, 1),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpConstant, 3),
					code.Make(code.OpArray, 4),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpClosure, 6, 0),
					code.Make(code.OpSetGlobal, 1),
					code.Make(code.OpGetGlobal, 1),
					code.Make(code.OpCall, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: "let manyArg = (a, b = 2) => { a; b; };",
				expectedConstants: []interface{}{
					2,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocalDefault, 1),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpPop),
						code.Make(code.OpGetLocal, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 0),
				},
			},
		}

		runCompilerTests(t, tests)
	})

	t.Run("should compile function calls with default argument overrides", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: "let manyArg = (a = 1) => { a }; manyArg(2)",
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSetLocalDefault, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpReturnValue),
					},
					2,
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpConstant, 2),
					code.Make(code.OpCall, 1),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestCompilerScopes(t *testing.T) {
	t.Run("should compile with scopes", func(t *testing.T) {
		compiler := New()
		if compiler.scopeIndex != 0 {
			t.Errorf("scopeIndex wrong. got=%d, want=%d", compiler.scopeIndex, 0)
		}
		globalSymbolTable := compiler.symbolTable

		compiler.emit(nil, code.OpMul)

		compiler.enterScope()
		if compiler.scopeIndex != 1 {
			t.Errorf("scopeIndex wrong. got=%d, want=%d", compiler.scopeIndex, 1)
		}

		compiler.emit(nil, code.OpSub)

		if len(compiler.scopes[compiler.scopeIndex].instructions) != 1 {
			t.Errorf("instructions length wrong. got=%d",
				len(compiler.scopes[compiler.scopeIndex].instructions))
		}

		last := compiler.scopes[compiler.scopeIndex].lastInstruction
		if last.opcode != code.OpSub {
			t.Errorf("lastInstruction.Opcode wrong. got=%d, want=%d",
				last.opcode, code.OpSub)
		}

		if compiler.symbolTable.Outer != globalSymbolTable {
			t.Errorf("compiler did not enclose symbolTable")
		}

		compiler.leaveScope()
		if compiler.scopeIndex != 0 {
			t.Errorf("scopeIndex wrong. got=%d, want=%d",
				compiler.scopeIndex, 0)
		}

		if compiler.symbolTable != globalSymbolTable {
			t.Errorf("compiler did not restore global symbol table")
		}
		if compiler.symbolTable.Outer != nil {
			t.Errorf("compiler modified global symbol table incorrectly")
		}

		compiler.emit(nil, code.OpAdd)

		if len(compiler.scopes[compiler.scopeIndex].instructions) != 2 {
			t.Errorf("instructions length wrong. got=%d",
				len(compiler.scopes[compiler.scopeIndex].instructions))
		}

		last = compiler.scopes[compiler.scopeIndex].lastInstruction
		if last.opcode != code.OpAdd {
			t.Errorf("lastInstruction.Opcode wrong. got=%d, want=%d",
				last.opcode, code.OpAdd)
		}

		previous := compiler.scopes[compiler.scopeIndex].previousInstruction
		if previous.opcode != code.OpMul {
			t.Errorf("previousInstruction.Opcode wrong. got=%d, want=%d",
				previous.opcode, code.OpMul)
		}
	})
}

func TestBuiltins(t *testing.T) {
	t.Run("should compile builtins", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: `
					len([]);
					push([], 1);
				`,
				expectedConstants: []interface{}{1},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpGetBuiltin, 2),
					code.Make(code.OpArray, 0),
					code.Make(code.OpCall, 1),
					code.Make(code.OpPop),
					code.Make(code.OpGetBuiltin, 6),
					code.Make(code.OpArray, 0),
					code.Make(code.OpConstant, 0),
					code.Make(code.OpCall, 2),
					code.Make(code.OpPop),
				},
			},
			{
				input: `
					() => { len([]) }`,
				expectedConstants: []interface{}{
					[]code.Instructions{
						code.Make(code.OpGetBuiltin, 2),
						code.Make(code.OpArray, 0),
						code.Make(code.OpCall, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 0, 0),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestClosures(t *testing.T) {
	t.Run("should compile closures", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: `
				(a) => {
					(b) => {
						a + b
					}
				}
				`,
				expectedConstants: []interface{}{
					[]code.Instructions{
						code.Make(code.OpGetFree, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpAdd),
						code.Make(code.OpReturnValue),
					},
					[]code.Instructions{
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpClosure, 0, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: `
				(a) => {
					(b) => {
						(c) => {
							a + b + c
						}
					}
				};
				`,
				expectedConstants: []interface{}{
					[]code.Instructions{
						code.Make(code.OpGetFree, 0),
						code.Make(code.OpGetFree, 1),
						code.Make(code.OpAdd),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpAdd),
						code.Make(code.OpReturnValue),
					},
					[]code.Instructions{
						code.Make(code.OpGetFree, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpClosure, 0, 2),
						code.Make(code.OpReturnValue),
					},
					[]code.Instructions{
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpClosure, 1, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 2, 0),
					code.Make(code.OpPop),
				},
			},
			{
				input: `
				let global = 55;
	
				() => {
					let a = 66;
	
					() => {
						let b = 77;
	
						() => {
							let c = 88;
	
							global + a + b + c;
						}
					}
				}
				`,
				expectedConstants: []interface{}{
					55,
					66,
					77,
					88,
					[]code.Instructions{
						code.Make(code.OpConstant, 3),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpGetGlobal, 0),
						code.Make(code.OpGetFree, 0),
						code.Make(code.OpAdd),
						code.Make(code.OpGetFree, 1),
						code.Make(code.OpAdd),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpAdd),
						code.Make(code.OpReturnValue),
					},
					[]code.Instructions{
						code.Make(code.OpConstant, 2),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpGetFree, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpClosure, 4, 2),
						code.Make(code.OpReturnValue),
					},
					[]code.Instructions{
						code.Make(code.OpConstant, 1),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpClosure, 5, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpConstant, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpClosure, 6, 0),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)
	})
}

func TestRegressionCompilerInstructions(t *testing.T) {
	tests := []struct {
		name, input  string
		constants    []interface{}
		instructions []code.Instructions
	}{
		{"mixed constant types", `1; "1"; 1; "1";`, []interface{}{1, "1"}, []code.Instructions{code.Make(code.OpConstant, 0), code.Make(code.OpPop), code.Make(code.OpConstant, 1), code.Make(code.OpPop), code.Make(code.OpConstant, 0), code.Make(code.OpPop), code.Make(code.OpConstant, 1), code.Make(code.OpPop)}},
		{"empty array", `[]`, nil, []code.Instructions{code.Make(code.OpArray, 0), code.Make(code.OpPop)}},
		{"empty hash", `{}`, nil, []code.Instructions{code.Make(code.OpHash, 0), code.Make(code.OpPop)}},
		{"multiply assign precedence", `let mut x = 2; x *= 3 + 4;`, []interface{}{2, 3, 4}, []code.Instructions{code.Make(code.OpConstant, 0), code.Make(code.OpSetGlobal, 0), code.Make(code.OpGetGlobal, 0), code.Make(code.OpConstant, 1), code.Make(code.OpConstant, 2), code.Make(code.OpAdd), code.Make(code.OpMul), code.Make(code.OpSetGlobal, 0), code.Make(code.OpGetGlobal, 0), code.Make(code.OpPop)}},
		{"nested collection indexing", `[[1]][0][0]`, []interface{}{1, 0}, []code.Instructions{code.Make(code.OpConstant, 0), code.Make(code.OpArray, 1), code.Make(code.OpArray, 1), code.Make(code.OpConstant, 1), code.Make(code.OpIndex), code.Make(code.OpConstant, 1), code.Make(code.OpIndex), code.Make(code.OpPop)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tt.input))
			prog := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("parser errors: %+v", p.Errors())
			}
			c := New()
			if err, stopped := c.Compile(prog); err != nil || stopped {
				t.Fatalf("compile error=%+v stopped=%v", err, stopped)
			}
			bc := c.Bytecode()
			if err := testInstructions(tt.instructions, bc.Instructions); err != nil {
				t.Error(err)
			}
			if err := testConstants(t, tt.constants, bc.Constants); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestTupleMutability(t *testing.T) {
	tests := []struct {
		name, input string
		wantError   bool
	}{
		{"first marked mutable", "let (mut a, b, c) = (1, 2, 3); a = 4;", false},
		{"middle not marked", "let (mut a, b, c) = (1, 2, 3); b = 4;", true},
		{"last not marked", "let (a, mut b, c) = (1, 2, 3); c++;", true},
		{"last marked mutable", "let (a, b, mut c) = (1, 2, 3); c++;", false},
		{"independent flags", "let (mut a, b, mut c) = (1, 2, 3); a++; c++;", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tt.input))
			prog := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("unexpected parser diagnostics: %+v", p.Errors())
			}
			err, stopped := New().Compile(prog)
			if stopped || (err != nil) != tt.wantError {
				t.Fatalf("err=%+v stopped=%v; want error=%v", err, stopped, tt.wantError)
			}
			if err != nil && err.ErrCode != exception.SharkErrorImmutableValue {
				t.Errorf("want immutable diagnostic, got %+v", err)
			}
		})
	}
}

func TestTypedReturnContract(t *testing.T) {
	tests := []struct {
		name, input string
		wantError   bool
	}{
		{"valid implicit", `let f = (): i64 => { 1; };`, false},
		{"valid explicit", `let f = (): i64 => { return 1; };`, false},
		{"valid indexed return", `let f = (): i64 => { [1,2][0]; };`, false},
		{"bad explicit branch", `let f = (a: bool): i64 => { if (a) { return "x"; }; return 1; };`, true},
		{"valid conditional", `let f = (a: bool): i64 => { if (a) { 1; } else { 2; }; };`, false},
		{"wrong implicit bool", `let f = (): bool => { 1; };`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tt.input))
			prog := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("unexpected parser diagnostics: %+v", p.Errors())
			}
			err, stopped := New().Compile(prog)
			if stopped || (err != nil) != tt.wantError {
				t.Fatalf("err=%+v stopped=%v; want error=%v", err, stopped, tt.wantError)
			}
			if err != nil && err.ErrCode != exception.SharkErrorTypeMismatch {
				t.Errorf("want type mismatch, got %+v", err)
			}
		})
	}
}

func TestRegressionCompilerDiagnostics(t *testing.T) {
	tests := []struct {
		name, input string
		code        exception.SharkErrorCode
	}{
		{"unknown identifier", "missingName + 1", exception.SharkErrorIdentifierNotFound},
		{"unknown assignment", "missingName = 1", exception.SharkErrorIdentifierNotFound},
		{"duplicate binding", "let a = 1; let a = 2;", exception.SharkErrorDuplicateIdentifier},
		{"immutable assignment", "let a = 1; a = 2;", exception.SharkErrorImmutableValue},
		{"immutable postfix", "let a = 1; a++;", exception.SharkErrorImmutableValue},
		{"immutable prefix", "let a = 1; --a;", exception.SharkErrorImmutableValue},
		{"immutable index", "let a = [1]; a[0] = 2;", exception.SharkErrorImmutableValue},
		{"top level return", "return 1;", exception.SharkErrorTopLeverReturn},
		{"typed initializer", `let a: i64 = "x";`, exception.SharkErrorTypeMismatch},
		{"typed reassignment", `let mut a: i64 = 1; a = "x";`, exception.SharkErrorTypeMismatch},
		{"call nonfunction", "let a = 1; a();", exception.SharkErrorNotCallable},
		{"too few args", "let f = (a: i64) => { a; }; f();", exception.SharkErrorArgumentCount},
		{"too many args", "let f = (a: i64) => { a; }; f(1, 2);", exception.SharkErrorArgumentCount},
		{"wrong arg type", `let f = (a: i64) => { a; }; f("x");`, exception.SharkErrorTypeMismatch},
		{"tuple deconstruct non tuple", "let (a, b) = 1;", exception.SharkErrorTypeMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("compiler panicked: %v", r)
				}
			}()
			p := parser.New(lexer.New(&tt.input))
			prog := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("expected parser success, got %+v", p.Errors())
			}
			err, _ := New().Compile(prog)
			if err == nil {
				t.Fatalf("expected compiler error %v", tt.code)
			}
			if err.ErrCode != tt.code {
				t.Errorf("error code=%v want=%v; error=%+v", err.ErrCode, tt.code, err)
			}
		})
	}
}

func TestRegressionCompilerRejectsInvalidContracts(t *testing.T) {
	tests := []struct{ name, input string }{
		{"tuple too many bindings", "let (a, b, c) = (1, 2);"},
		{"tuple too few bindings", "let (a, b) = (1, 2, 3);"},
		{"tuple identifier too many bindings", "let pair = (1, 2); let (a, b, c) = pair;"},
		{"wrong implicit return type", `let f = (): i64 => { "bad"; };`},
		{"wrong explicit return type", `let f = (): i64 => { return "bad"; };`},
		{"duplicate parameter", "let f = (a: i64, a: i64) => { a; };"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("compiler panicked instead of rejecting %q: %v", tt.input, r)
				}
			}()
			p := parser.New(lexer.New(&tt.input))
			prog := p.ParseProgram()
			if len(p.Errors()) != 0 {
				return
			}
			if err, _ := New().Compile(prog); err == nil {
				t.Errorf("compiler accepted invalid contract %q", tt.input)
			}
		})
	}
}

func TestRecursiveFunctions(t *testing.T) {
	t.Run("should compile recursive functions", func(t *testing.T) {
		tests := []compilerTestCase{
			{
				input: `
				let countDown = (x) => { countDown(x - 1); };
				countDown(1);
				`,
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpCurrentClosure),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSub),
						code.Make(code.OpCall, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 1, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpConstant, 0),
					code.Make(code.OpCall, 1),
					code.Make(code.OpPop),
				},
			},
			{
				input: `
				let wrapper = () => {
					let countDown = (x) => { countDown(x - 1); };
					countDown(1);
				};
				wrapper();
				`,
				expectedConstants: []interface{}{
					1,
					[]code.Instructions{
						code.Make(code.OpCurrentClosure),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpConstant, 0),
						code.Make(code.OpSub),
						code.Make(code.OpCall, 1),
						code.Make(code.OpReturnValue),
					},
					[]code.Instructions{
						code.Make(code.OpClosure, 1, 0),
						code.Make(code.OpSetLocal, 0),
						code.Make(code.OpGetLocal, 0),
						code.Make(code.OpConstant, 0),
						code.Make(code.OpCall, 1),
						code.Make(code.OpReturnValue),
					},
				},
				expectedInstructions: []code.Instructions{
					code.Make(code.OpClosure, 2, 0),
					code.Make(code.OpSetGlobal, 0),
					code.Make(code.OpGetGlobal, 0),
					code.Make(code.OpCall, 0),
					code.Make(code.OpPop),
				},
			},
		}

		runCompilerTests(t, tests)

	})
}

func runCompilerTests(t *testing.T, tests []compilerTestCase) {
	t.Helper()

	for _, tt := range tests {
		program := parse(tt.input)

		compiler := New()

		if err, _ := compiler.Compile(program); err != nil {
			t.Fatalf("compiler error: %+v", err)
		}

		bytecode := compiler.Bytecode()

		if err := testInstructions(tt.expectedInstructions, bytecode.Instructions); err != nil {
			t.Fatalf("testInstructions failed: %s", err)
		}

		if err := testConstants(t, tt.expectedConstants, bytecode.Constants); err != nil {
			t.Fatalf("testConstants failed: %s", err)
		}
	}
}

func TestDoubleCompilation(t *testing.T) {
	tests := []struct {
		input        string
		values       []float64
		instructions []code.Instructions
	}{
		{"34.5385;", []float64{34.5385}, []code.Instructions{code.Make(code.OpConstant, 0), code.Make(code.OpPop)}},
		{"1.25 + 2.5;", []float64{1.25, 2.5}, []code.Instructions{code.Make(code.OpConstant, 0), code.Make(code.OpConstant, 1), code.Make(code.OpAdd), code.Make(code.OpPop)}},
		{"1.25; 1.25;", []float64{1.25}, []code.Instructions{code.Make(code.OpConstant, 0), code.Make(code.OpPop), code.Make(code.OpConstant, 0), code.Make(code.OpPop)}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := parser.New(lexer.New(&tt.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("parser errors: %+v", p.Errors())
			}
			c := New()
			if err, stopped := c.Compile(program); err != nil || stopped {
				t.Fatalf("compiler error: %+v, stopped=%t", err, stopped)
			}
			bc := c.Bytecode()
			var want []byte
			for _, ins := range tt.instructions {
				want = append(want, ins...)
			}
			if !bytes.Equal(bc.Instructions, want) {
				t.Fatalf("instructions: want %v, got %v", want, bc.Instructions)
			}
			if len(bc.Constants) != len(tt.values) {
				t.Fatalf("constant count: want %d, got %d", len(tt.values), len(bc.Constants))
			}
			for i, value := range tt.values {
				got, ok := bc.Constants[i].(*object.Double)
				if !ok || got.Value != value {
					t.Errorf("constant %d: want double %v, got %+v", i, value, bc.Constants[i])
				}
			}
		})
	}
	t.Run("should reject incompatible declared types", func(t *testing.T) {
		for _, input := range []string{"let x: i64 = 1.25;", "let x: double = 1;", "let mut x: double = 1.25; x = 1;", "let f = (): double => { 1; };", "let f = (x: double): double => { x; }; f(1);"} {
			t.Run(input, func(t *testing.T) {
				p := parser.New(lexer.New(&input))
				program := p.ParseProgram()
				if len(p.Errors()) != 0 {
					t.Fatalf("parser errors: %+v", p.Errors())
				}
				err, _ := New().Compile(program)
				if err == nil || err.ErrCode != exception.SharkErrorTypeMismatch {
					t.Fatalf("expected compiler type mismatch, got %+v", err)
				}
			})
		}
	})
}

func TestStructTypeChecking(t *testing.T) {
	const base = `type S struct<a:double=4.32,mut b:bool,c:i64?=10,>; `
	cases := []struct {
		name, input string
		valid       bool
	}{
		{"named", base + `let x:S={b:true,a:23.56}; x.b;`, true},
		{"positional", base + `let x:S={1.25,true};`, true},
		{"override optional", base + `let x:S={1.25,true,20};`, true},
		{"mutate", base + `let x:S={1.25,true}; x.b=false;`, true},
		{"read typed field", base + `let x:S={1.25,true}; let n:i64=x.c;`, true},
		{"implicit default can be omitted", base + `let x:S={b:true};`, true},
		{"missing mutable", base + `let x:S={a:2.5};`, false},
		{"missing positional", base + `let x:S={2.5};`, false},
		{"too many positional", base + `let x:S={1.25,true,10,20};`, false},
		{"unknown field", base + `let x:S={a:1.25,b:true,z:1};`, false},
		{"duplicate initializer", base + `let x:S={a:1.25,b:true,a:2.5};`, false},
		{"nonidentifier key", base + `let x:S={"a":1.25,b:true};`, false},
		{"wrong positional type", base + `let x:S={true,1.25};`, false},
		{"wrong named type", base + `let x:S={a:1.25,b:2};`, false},
		{"wrong optional type", base + `let x:S={a:1.25,b:true,c:false};`, false},
		{"immutable field", base + `let x:S={1.25,true}; x.c=10;`, false},
		{"immutable required field", base + `let x:S={1.25,true}; x.a=5.0;`, false},
		{"wrong assignment type", base + `let x:S={1.25,true}; x.b=10;`, false},
		{"new field assignment", base + `let x:S={1.25,true}; x.z=10;`, false},
		{"unknown read", base + `let x:S={1.25,true}; x.z;`, false},
		{"wrong read type", base + `let x:S={1.25,true}; let n:i64=x.b;`, false},
		{"nonstruct member", `let x=1; x.a;`, false},
		{"positional without expected type", `let x={1,2};`, false},
		{"optional without default", `type S struct<a:i64?>;`, false},
		{"untyped optional without default", `type S struct<a?>;`, false},
		{"wrong optional default", `type S struct<a:i64?=true>;`, false},
		{"wrong required default", `type S struct<a:bool=1>;`, false},
		{"undefined default", `type S struct<a:i64?=missing>;`, false},
		{"duplicate field", `type S struct<a:i64,a:bool>;`, false},
		{"unknown field type", `type S struct<a:Missing>;`, false},
		{"unknown array field type", `type S struct<a:array<Missing>>;`, false},
		{"duplicate declaration", `type S struct<a:i64>; type S struct<b:i64>;`, false},
		{"mutable optional must be supplied", `type S struct<mut a:i64?=1>; let x:S={};`, false},
		{"mutable optional supplied", `type S struct<mut a:i64?=1>; let x:S={2}; x.a=3;`, true},
		{"all optional", `type S struct<a:i64?=1,b:bool?=true>; let x:S={};`, true},
		{"optional before required named", `type S struct<a:i64?=1,b:bool>; let x:S={b:true};`, true},
		{"optional before required positional", `type S struct<a:i64?=1,b:bool>; let x:S={true};`, false},
		{"empty", `type S struct<>; let x:S={};`, true},
		{"inferred from default", `type S struct<mut a=1>; let x:S={2}; x.a=3;`, true},
		{"inferred default mismatch", `type S struct<a=1>; let x:S={true};`, false},
		{"infer initializer", `type S struct<mut a>; let x:S={2}; x.a=3;`, true},
		{"inferred initializer mismatch", `type S struct<mut a>; let x:S={2}; x.a=false;`, false},
		{"explicit any", `type S struct<mut a:any=10>; let x:S={true}; x.a=2; x.a="ok";`, true},
		{"same shape", `type A struct<a:i64>; type B struct<a:i64>; let x:A={1}; let y:B=x;`, true},
		{"different names", `type A struct<a:i64>; type B struct<b:i64>; let x:A={1}; let y:B=x;`, false},
		{"different order", `type A struct<a:i64,b:i64>; type B struct<b:i64,a:i64>; let x:A={1,2}; let y:B=x;`, false},
		{"different mutability", `type A struct<a:i64>; type B struct<mut a:i64>; let x:A={1}; let y:B=x;`, false},
		{"different optionality", `type A struct<a:i64>; type B struct<a:i64?=1>; let x:A={1}; let y:B=x;`, false},
		{"different field type", `type A struct<a:i64>; type B struct<a:bool>; let x:A={1}; let y:B=x;`, false},
		{"nested", `type A struct<mut a:i64>; type B struct<inner:A>; let x:B={inner:{1}}; x.inner.a=2;`, true},
		{"nested mismatch", `type A struct<a:i64>; type B struct<inner:A>; let x:B={inner:{true}};`, false},
		{"nested inference", `type A struct<mut a>; type B struct<inner:A>; let x:B={inner:{1}}; x.inner.a=2;`, true},
		{"nested inference mismatch", `type A struct<mut a>; type B struct<inner:A>; let x:B={inner:{1}}; x.inner.a=true;`, false},
		{"constructor inference", `type S struct<a:i64>; let x=S({1}); let y:i64=x.a;`, true},
		{"array of structs", `type S struct<a:i64>; let x:S={1}; let xs:array<S> = [x]; let n:i64=xs[0].a;`, true},
		{"typed argument", `type S struct<a:i64>; let f=(x:S):i64=>{ x.a; }; f({1});`, true},
		{"wrong typed argument", `type S struct<a:i64>; let f=(x:S):i64=>{ x.a; }; f({true});`, false},
		{"typed return", `type S struct<a:i64>; let f=():S=>{ return {1}; }; let x:S=f();`, true},
		{"dynamic var", `type S struct<mut a:any>; var x=S({1}); x.a=true;`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tc.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("unexpected parser errors: %+v", p.Errors())
			}
			err, stopped := New().Compile(program)
			if stopped || (err == nil) != tc.valid {
				t.Fatalf("valid=%v, stopped=%v, error=%+v", tc.valid, stopped, err)
			}
		})
	}
}

func TestStructSymbolType(t *testing.T) {
	input := `type S struct<a:double,mut b:bool,c:i64?=10>; let x:S={1.25,true};`
	p := parser.New(lexer.New(&input))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	c := New()
	if err, stopped := c.Compile(program); err != nil || stopped {
		t.Fatal(err, stopped)
	}
	s, ok := c.symbolTable.Resolve("x")
	if !ok || types.SharkDisplayType(s.ObjType) != "struct<a:double,mut b:bool,c:i64?>" {
		t.Fatalf("invalid symbol: %+v", s)
	}
}

func TestThisTypeChecking(t *testing.T) {
	cases := []struct {
		name, input string
		valid       bool
	}{
		{"untyped fields", `type P struct<name,mut age,greet?=()=>{puts(this.name," is ",this.age);}>; let p:P={"Peter",26}; p.greet();`, true},
		{"typed field", `type S struct<a:i64,get?=():i64=>{this.a;}>; let x:S={1}; let n:i64=x.get();`, true},
		{"forward field", `type S struct<get?=():i64=>{this.a;},a:i64>; let x:S={a:1}; x.get();`, true},
		{"forward inferred default", `type S struct<get?=():i64=>{this.a;},a?=1>; let x:S={}; x.get();`, true},
		{"typed parameter", `type S struct<mut a:i64,set?=(v:i64)=>{this.a=v;}>; let x:S={1}; x.set(2);`, true},
		{"nested capture", `type S struct<a:i64,get?=()=>{let f=()=>{this.a;}; f();}>; let x:S={1}; x.get();`, true},
		{"bare this", `type S struct<a:i64,get?=()=>{this;}>; let x:S={1}; x.get();`, true},
		{"any field", `type S struct<mut a:any,set?=()=>{this.a=true;}>; let x:S={1}; x.set();`, true},
		{"outside", `this;`, false},
		{"outside member", `this.a;`, false},
		{"ordinary function", `let f=()=>{this.a;};`, false},
		{"scalar default", `type S struct<a:i64,b?=this.a>;`, false},
		{"outside initializer", `type S struct<a:i64>; let x:S={this.a};`, false},
		{"outside initializer lambda", `type S struct<a:i64,f?=()=>{1;}>; let x:S={1,()=>{this.a;}};`, false},
		{"unknown field", `type S struct<a:i64,f?=()=>{this.b;}>;`, false},
		{"unknown forward field", `type S struct<f?=()=>{this.b;},a:i64>;`, false},
		{"immutable", `type S struct<a:i64,f?=()=>{this.a=2;}>;`, false},
		{"immutable inferred", `type S struct<a,f?=()=>{this.a=2;}>;`, false},
		{"wrong assignment", `type S struct<mut a:i64,f?=()=>{this.a=false;}>;`, false},
		{"wrong forward assignment", `type S struct<f?=()=>{this.a=false;},mut a:i64>;`, false},
		{"wrong return", `type S struct<a:bool,f?=():i64=>{this.a;}>;`, false},
		{"wrong inferred default return", `type S struct<f?=():i64=>{this.a;},a?=true>;`, false},
		{"new field", `type S struct<a:i64,f?=()=>{this.b=2;}>;`, false},
		{"rebind receiver", `type S struct<a:i64,f?=()=>{this=1;}>;`, false},
		{"wrong arity", `type S struct<a:i64,f?=()=>{this.a;}>; let x:S={1}; x.f(1);`, false},
		{"wrong arg type", `type S struct<mut a:i64,f?=(v:i64)=>{this.a=v;}>; let x:S={1}; x.f(true);`, false},
		{"reserved parameter", `let f=(a:i64,this:i64)=>{a;};`, false},
		{"wrong self arity", `type S struct<a:i64,f?=(v:i64)=>{this.f();}>;`, false},
		{"wrong forward argument", `type S struct<a:i64,f?=()=>{this.g(true);},g?=(v:i64)=>{v;}>;`, false},
		{"wrong forward method return", `type S struct<a:i64,f?=():i64=>{this.g();},g?=():bool=>{true;}>;`, false},
		{"context does not leak", `type S struct<a:i64,f?=()=>{this.a;}>; this.a;`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tc.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				// A reserved parameter can also be rejected by the parser.
				if tc.name == "reserved parameter" {
					return
				}
				t.Fatalf("unexpected parser errors: %+v", p.Errors())
			}
			err, stopped := New().Compile(program)
			if stopped || (err == nil) != tc.valid {
				t.Fatalf("valid=%v stopped=%v error=%+v", tc.valid, stopped, err)
			}
		})
	}
}

func TestStructLayoutConstantDeduplication(t *testing.T) {
	makeLayout := func() *object.StructLayout {
		schema := types.TSharkStruct{Fields: []types.TSharkStructField{
			{Name: "a", TypeName: "i64", Identity: "i64"},
			{Name: "f", TypeName: "func<()->any>", Identity: "func<()->any>", Optional: true},
		}}
		return object.NewStructLayout(schema, []int{0, 1}, map[int]int{1: 0})
	}
	cases := []struct {
		name   string
		change func(*object.StructLayout)
		same   bool
	}{
		{"identical", func(l *object.StructLayout) {}, true},
		{"permutation", func(l *object.StructLayout) { l.Order = []int{1, 0} }, false},
		{"receiver capture", func(l *object.StructLayout) { l.Receivers[1] = 1 }, false},
		{"explicit method", func(l *object.StructLayout) { l.Receivers = nil }, false},
		{"field name", func(l *object.StructLayout) { l.Schema.Fields[0].Name = "b" }, false},
		{"field type", func(l *object.StructLayout) {
			l.Schema.Fields[0].TypeName = "double"
			l.Schema.Fields[0].Identity = "double"
		}, false},
		{"identity", func(l *object.StructLayout) { l.Schema.Fields[0].Identity = "different" }, false},
		{"mutability", func(l *object.StructLayout) { l.Schema.Fields[0].Mutable = true }, false},
		{"optionality", func(l *object.StructLayout) { l.Schema.Fields[0].Optional = true }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := New()
			a, b := makeLayout(), makeLayout()
			tc.change(b)
			// A user string may have exactly the same printable representation.
			s := &object.String{Value: a.Inspect()}
			before := c.addConstant(s)
			ai := c.addConstant(a)
			bi := c.addConstant(b)
			if ai == before || (ai == bi) != tc.same {
				t.Fatalf("indices: string=%d a=%d b=%d", before, ai, bi)
			}
			if after := c.addConstant(s); after != before {
				t.Fatal("layout interfered with ordinary string deduplication")
			}
			c = New()
			ai = c.addConstant(a)
			before = c.addConstant(s)
			if ai == before {
				t.Fatal("ordinary string aliases layout")
			}
		})
	}
}

func parse(input string) *ast.Program {
	l := lexer.New(&input)
	p := parser.New(l)
	return p.ParseProgram()
}

func testInstructions(expected []code.Instructions, actual code.Instructions) error {
	concatted := concatInstructions(expected)

	if len(actual) != len(concatted) {
		return fmt.Errorf("wrong instructions length.\nwant=%q\ngot =%q", concatted, actual)
	}

	for i, ins := range concatted {
		if actual[i] != ins {
			return fmt.Errorf("wrong instruction at %d.\nwant=%q\ngot =%q", i, concatted, actual)
		}
	}

	return nil
}

func concatInstructions(s []code.Instructions) code.Instructions {
	out := code.Instructions{}

	for _, ins := range s {
		out = append(out, ins...)
	}

	return out
}

func testConstants(t *testing.T, expected []interface{}, actual []object.Object) error {
	t.Helper()
	if len(expected) != len(actual) {
		return fmt.Errorf("wrong number of constants. got=%d, want=%d", len(actual), len(expected))
	}

	for i, constant := range expected {
		switch constant := constant.(type) {
		case int:
			if err := testIntegerObject(int64(constant), actual[i]); err != nil {
				return fmt.Errorf("constant %d - testIntegerObject failed: %s", i, err)
			}
		case string:
			if err := testStringObject(constant, actual[i]); err != nil {
				return fmt.Errorf("constant %d - testStringObject failed: %s", i, err)
			}
		case []code.Instructions:
			fn, ok := actual[i].(*object.CompiledFunction)
			if !ok {
				return fmt.Errorf("constant %d - object is not CompiledFunction. got=%T (%+v)", i, actual[i], actual[i])
			}

			if err := testInstructions(constant, fn.Instructions); err != nil {
				return fmt.Errorf("constant %d - testInstructions failed: %s", i, err)
			}
		}
	}

	return nil
}

func testStringObject(expected string, actual object.Object) error {
	result, ok := actual.(*object.String)
	if !ok {
		return fmt.Errorf("object is not String. got=%T (%+v)", actual, actual)
	}

	if result.Value != expected {
		return fmt.Errorf("object has wrong value. got=%q, want=%q", result.Value, expected)
	}

	return nil
}

func testIntegerObject(expected int64, actual object.Object) error {
	result, ok := actual.(*object.Int64)
	if !ok {
		return fmt.Errorf("object is not Integer. got=%T (%+v)", actual, actual)
	}

	if result.Value != expected {
		return fmt.Errorf("object has wrong value. got=%d, want=%d", result.Value, expected)
	}

	return nil
}

func TestImplicitStructDefaults(t *testing.T) {
	cases := []struct {
		name, input, explicit string
		wantErr               exception.SharkErrorCode
	}{
		{"reported_method", `type P struct<name,mut age,greet=()=>{puts(this.name," is ",this.age," years old!");}>; let p:P={"Peter",26}; p.greet();`, `type P struct<name,mut age,greet?=()=>{puts(this.name," is ",this.age," years old!");}>; let p:P={"Peter",26}; p.greet();`, 0},
		{"receiver_and_typeof", `type S struct<mut a:i64,get=()=>{this.a;}>; let x:S={1}; x.a=5; x.get(); typeof(x);`, `type S struct<mut a:i64,get?=()=>{this.a;}>; let x:S={1}; x.a=5; x.get(); typeof(x);`, 0},
		{"typed_scalar", `type S struct<a:i64=7>; let x:S={}; let n:i64=x.a; typeof(x);`, `type S struct<a:i64?=7>; let x:S={}; let n:i64=x.a; typeof(x);`, 0},
		{"inferred_scalar", `type S struct<a=7>; let x:S={}; let n:i64=x.a;`, `type S struct<a?=7>; let x:S={}; let n:i64=x.a;`, 0},
		{"named_before_required", `type S struct<a:i64=7,b:bool>; let x:S={b:true}; x.a;`, `type S struct<a:i64?=7,b:bool>; let x:S={b:true}; x.a;`, 0},
		{"scalar_override", `type S struct<a:i64=7>; let x:S={a:9}; x.a;`, `type S struct<a:i64?=7>; let x:S={a:9}; x.a;`, 0},
		{"method_override", `type S struct<a:i64,get=()=>{this.a;}>; let x:S={1,()=>{9;}}; x.get();`, `type S struct<a:i64,get?=()=>{this.a;}>; let x:S={1,()=>{9;}}; x.get();`, 0},
		{"fresh_nested_default", `type A struct<mut a:i64>; type B struct<inner:A={1}>; let x:B={}; let y:B={}; x.inner.a=4; y.inner.a;`, `type A struct<mut a:i64>; type B struct<inner:A?={1}>; let x:B={}; let y:B={}; x.inner.a=4; y.inner.a;`, 0},
		{"lexical_capture", `let f=(offset:i64)=>{type S struct<a:i64,get=()=>{offset+this.a;}>; let x:S={2}; x.get();}; f(5);`, `let f=(offset:i64)=>{type S struct<a:i64,get?=()=>{offset+this.a;}>; let x:S={2}; x.get();}; f(5);`, 0},
		{"same_struct_identity", `type A struct<a:i64=1>; type B struct<a:i64?=2>; let x:A={}; let y:B=x;`, `type A struct<a:i64?=1>; type B struct<a:i64?=2>; let x:A={}; let y:B=x;`, 0},
		{"mutable_default_supplied", `type S struct<mut a:i64=1>; let x:S={2}; x.a=3;`, `type S struct<mut a:i64=1>; let x:S={2}; x.a=3;`, 0},
		{"required_without_default", `type S struct<a:i64,b=2>; let x:S={};`, "", exception.SharkErrorTypeMismatch},
		{"mutable_default_still_required", `type S struct<mut a:i64=1>; let x:S={};`, "", exception.SharkErrorTypeMismatch},
		{"explicit_mutable_optional_still_required", `type S struct<mut a:i64?=1>; let x:S={};`, "", exception.SharkErrorTypeMismatch},
		{"optional_without_default", `type S struct<a:i64?>;`, "", exception.SharkErrorTypeMismatch},
		{"invalid_default_even_if_overridden", `type S struct<a:i64=true>; let x:S={1};`, "", exception.SharkErrorTypeMismatch},
		{"invalid_override", `type S struct<a=1>; let x:S={a:true};`, "", exception.SharkErrorTypeMismatch},
		{"invalid_method_receiver", `type S struct<a:i64,get=()=>{this.missing;}>;`, "", exception.SharkErrorTypeMismatch},
		{"immutable_default", `type S struct<a=1>; let x:S={}; x.a=2;`, "", exception.SharkErrorImmutableValue},
		{"required_shape_distinct", `type A struct<a:i64>; type B struct<a:i64=1>; let x:A={1}; let y:B=x;`, "", exception.SharkErrorTypeMismatch},
	}
	compile := func(t *testing.T, input string) (*Compiler, *exception.SharkError) {
		t.Helper()
		p := parser.New(lexer.New(&input))
		program := p.ParseProgram()
		if len(p.Errors()) != 0 {
			t.Fatalf("unexpected parser errors: %+v", p.Errors())
		}
		c := New()
		err, stopped := c.Compile(program)
		if stopped {
			t.Fatal("compilation stopped unexpectedly")
		}
		return c, err
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.explicit == "" {
				_, err := compile(t, tc.input)
				if err == nil || err.ErrCode != tc.wantErr {
					t.Fatalf("expected error %v, got %+v", tc.wantErr, err)
				}
				return
			}
			want, err := compile(t, tc.explicit)
			if err != nil {
				t.Fatalf("explicit reference failed: %+v", err)
			}
			got, err := compile(t, tc.input)
			if err != nil {
				if tc.name == "reported_method" && err.ErrCode == exception.SharkErrorTypeMismatch {
					def, ok := got.lookupStruct("P")
					if ok && !def.Schema.Fields[2].Optional {
						t.Fatalf("reproduced: defaulted greet is still required: %+v", err)
					}
				}
				t.Fatalf("implicit default failed: %+v", err)
			}
			if !reflect.DeepEqual(got.Bytecode(), want.Bytecode()) {
				t.Fatalf("implicit and explicit defaults emitted different bytecode:\n%s\nwant:\n%s", got.Bytecode().ToString(), want.Bytecode().ToString())
			}
		})
	}
}
