package vm

import (
	"fmt"
	"math"
	"reflect"
	"shark/ast"
	"shark/bytecode"
	"shark/code"
	"shark/compiler"
	"shark/config"
	"shark/exception"
	"shark/lexer"
	"shark/object"
	"shark/parser"
	"shark/serializer"
	"shark/types"
	"testing"
)

type vmTestCase struct {
	input    string
	expected interface{}
}

func TestIntegerArithmetic(t *testing.T) {
	t.Run("should evaluate integer arithmetic", func(t *testing.T) {
		tests := []vmTestCase{
			{"1", 1},
			{"2", 2},
			{"1 + 2", 3},
			{"1 - 2", -1},
			{"1 * 2", 2},
			{"4 ** 2", 16},
			{"4 / 2", 2},
			{"50 / 2 * 2 + 10 - 5", 55},
			{"5 + 5 + 5 + 5 - 10", 10},
			{"2 * 2 * 2 * 2 * 2", 32},
			{"5 * 2 + 10", 20},
			{"5 + 2 * 10", 25},
			{"5 * (2 + 10)", 60},
			{"-5", -5},
			{"-10", -10},
			{"-50 + 100 + -50", 0},
			{"5 * -10", -50},
			{"5 * (-10)", -50},
		}

		runVmTests(t, tests)
	})
}

func TestBooleanExpressions(t *testing.T) {
	t.Run("should evaluate boolean expressions", func(t *testing.T) {
		tests := []vmTestCase{
			{"true", true},
			{"false", false},
			{"1 < 2", true},
			{"1 > 2", false},
			{"1 < 1", false},
			{"1 > 1", false},
			{"3 <= 3", true},
			{"3 >= 3", true},
			{"3 <= 2", false},
			{"3 >= 2", true},
			{"1 == 1", true},
			{"1 != 1", false},
			{"1 == 2", false},
			{"1 != 2", true},
			{"true == true", true},
			{"false == false", true},
			{"true == false", false},
			{"true != false", true},
			{"false != true", true},
			{"(1 < 2) == true", true},
			{"(1 < 2) == false", false},
			{"(1 > 2) == true", false},
			{"(1 > 2) == false", true},
			{"!(if (false) { 5 })", true},
			{"true && true", true},
			{"true && false", false},
			{"false && true", false},
			{"false && false", false},
			{"true || true", true},
			{"true || false", true},
			{"false || true", true},
			{"false || false", false},
		}

		runVmTests(t, tests)
	})
}

func TestConditionals(t *testing.T) {
	t.Run("should evaluate conditionals", func(t *testing.T) {
		tests := []vmTestCase{
			{"if (true) { 10 }", 10},
			{"if (true) { 10 } else { 20 }", 10},
			{"if (false) { 10 } else { 20 }", 20},
			{"if (1) { 10 }", 10},
			{"if (1 < 2) { 10 }", 10},
			{"if (1 > 2) { 10 } else { 20 }", 20},
			{"if (1 < 2) { 10 } else { 20 }", 10},
			{"if (1 > 2) { 10 }", Null},
			{"if (false) { 10 }", Null},
			{"if ((if (false) { 10 })) { 10 } else { 20 }", 20},
		}

		runVmTests(t, tests)
	})
}

func TestWhileStatement(t *testing.T) {
	t.Run("should evaluate while statements", func(t *testing.T) {
		tests := []vmTestCase{
			{"let mut a = 0; while (a < 10) { a = a + 1; }; a", 10},
			{"let mut a = 5; while (a > 0) { a = a - 1; }; a", 0},
			{"let mut a = 10; while (a >= 5) { a--; }; a", 4},
			{"let mut a = 10; while (a <= 20) { a += 1; }; a", 21},
			{"let mut sum = 2; let mut i = 1; while (i <= 5) { sum *= 2; i++; }; sum", 64},
		}

		runVmTests(t, tests)
	})
}

func TestGlobalLetStatements(t *testing.T) {
	t.Run("should evaluate global let statements", func(t *testing.T) {
		tests := []vmTestCase{
			{"let one = 1; one", 1},
			{"let one = 1; let two = 2; one + two", 3},
			{"let one = 1; let two = one + one; one + two", 3},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate global let reassign expressions", func(t *testing.T) {
		tests := []vmTestCase{
			{"let mut one = 1; one = 3", 3},
			{"let mut x = 1; let y = 2; x = y", 2},
			{"let mut one = 1; let mut two = 2; let three = one = two = 3; three", 3},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate global let reassign expressions with value change", func(t *testing.T) {
		tests := []vmTestCase{
			{"let mut one = 1; one += 3", 4},
			{"let mut x = 5; let y = 2; x -= y", 3},
			{"let mut z = 2; z *= 3", 6},
			{"let mut y = 10; y /= 2", 5},
		}

		runVmTests(t, tests)
	})
}

func TestStringExpressions(t *testing.T) {
	t.Run("should evaluate string expressions", func(t *testing.T) {
		tests := []vmTestCase{
			{`"shark"`, "shark"},
			{`"sha" + "rk"`, "shark"},
			{`"sha" + "rk" + "y"`, "sharky"},
		}

		runVmTests(t, tests)
	})
}

func TestArrayLiterals(t *testing.T) {
	t.Run("should evaluate array literals", func(t *testing.T) {
		tests := []vmTestCase{
			{"[]", []int{}},
			{"[1, 2, 3]", []int{1, 2, 3}},
			{"[1 + 2, 3 * 4, 5 + 6]", []int{3, 12, 11}},
		}

		runVmTests(t, tests)
	})
}

func TestTupleLiterals(t *testing.T) {
	t.Run("should evaluate tuple literals", func(t *testing.T) {
		tests := []vmTestCase{
			{"(1, 2, 3)", object.Tuple{Elements: []object.Object{&object.Int64{Value: 1}, &object.Int64{Value: 2}, &object.Int64{Value: 3}}}},
			{"(1 + 2, 3 * 4, 5 + 6)", object.Tuple{Elements: []object.Object{&object.Int64{Value: 3}, &object.Int64{Value: 12}, &object.Int64{Value: 11}}}},
		}

		runVmTests(t, tests)
	})
}

func TestTupleDestructuring(t *testing.T) {
	t.Run("should evaluate tuple destructuring", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
            let a = (1, 2, 3);
            let (x, y, z) = a;
            x;
            `,
				expected: 1,
			},
			{
				input: `
			let a = (1, 2, 3);
			let (x, y, z) = a;
			y;
			`,
				expected: 2,
			},
			{
				input: `
			let a = (1, 2, 3);
			let (x, y, z) = a;
			z;
			`,
				expected: 3,
			},
		}

		runVmTests(t, tests)
	})
}

func TestRangeOperator(t *testing.T) {
	t.Run("should evaluate range operator between numbers", func(t *testing.T) {
		tests := []vmTestCase{
			{"1..5", []int{1, 2, 3, 4, 5}},
			{"1..1", []int{1}},
			{"1..0", []int{1, 0}},
			{"0..1", []int{0, 1}},
			{"0..0", []int{0}},
			{"2..-2", []int{2, 1, 0, -1, -2}},
		}
		runVmTests(t, tests)
	})
}

func runVmTests(t *testing.T, tests []vmTestCase) {
	t.Helper()

	for _, tt := range tests {
		program := parse(tt.input)

		comp := compiler.New()

		if err, _ := comp.Compile(program); err != nil {
			t.Fatalf("compiler error: %+v", err)
		}

		vm := NewDefault(comp.Bytecode())

		if err := vm.Run(); err != nil {
			t.Fatalf("vm error: %+v", err)
		}

		stackElem := vm.LastPoppedStackElem()

		testExpectedObject(t, tt.expected, stackElem)
	}
}

func TestHashLiterals(t *testing.T) {
	t.Run("should evaluate hash literals", func(t *testing.T) {
		tests := []vmTestCase{
			{"{}", map[object.HashKey]int64{}},
			{"{1: 2, 2: 3}", map[object.HashKey]int64{
				(&object.Int64{Value: 1}).HashKey(): 2,
				(&object.Int64{Value: 2}).HashKey(): 3,
			}},
			{"{1 + 1: 2 * 2, 3 + 3: 4 * 4}", map[object.HashKey]int64{
				(&object.Int64{Value: 2}).HashKey(): 4,
				(&object.Int64{Value: 6}).HashKey(): 16,
			}},
		}

		runVmTests(t, tests)
	})
}

func TestIndexExpressions(t *testing.T) {
	t.Run("should evaluate array index expressions", func(t *testing.T) {
		tests := []vmTestCase{
			{"[1, 2, 3][1]", 2},
			{"[1, 2, 3][0 + 2]", 3},
			{"[[1, 1, 1]][0][0]", 1},
			{"[][0]", Null},
			{"[1, 2, 3][99]", Null},
			{"[1][-1]", Null},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate hash index expressions", func(t *testing.T) {
		tests := []vmTestCase{
			{"{1: 1, 2: 2}[1]", 1},
			{"{1: 1, 2: 2}[2]", 2},
			{"{1: 1}[0]", Null},
			{"{}[0]", Null},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate tuple index expressions", func(t *testing.T) {
		tests := []vmTestCase{
			{"(1, 2, 3)[1]", 2},
			{"(1, 2, 3)[0 + 2]", 3},
			{"(1, 2, 3)[99]", Null},
			{"(1, 2, 3)[-1]", Null},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate string index expressions", func(t *testing.T) {
		tests := []vmTestCase{
			{`"shark"[0]`, "s"},
			{`"shark"[1]`, "h"},
			{`"shark"[4]`, "k"},
			{`"shark"[10]`, Null},
			{`"shark"[-1]`, Null},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate index reassign expressions", func(t *testing.T) {
		tests := []vmTestCase{
			{"let mut x = [1, 2, 3]; x[1] = 10; x[1]", 10},
			{"let mut x = {1: 1, 2: 2}; x[1] = 10; x[1]", 10},
		}

		runVmTests(t, tests)
	})
}

func TestCallingFunctionsWithDefaultArguments(t *testing.T) {
	t.Run("should evaluate calling functions with default arguments", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let test = (a = 1) => { a; };
			test();
			`,
				expected: 1,
			},
			{
				input: `
			let test = (a = 1) => { a; };
			test(2);
			`,
				expected: 2,
			},
			{
				input: `
			let test = (a = 1, b = 2) => { a + b; };
			test();
			`,
				expected: 3,
			},
			{
				input: `
			let test = (a = 1, b = 2) => { a + b; };
			test(2);
			`,
				expected: 4,
			},
			{
				input: `
			let test = (a = 1, b = 2) => { a + b; };
			test(2, 3);
			`,
				expected: 5,
			},
			{
				input: `
			let arr = [5, 20, 30]
			let test = (a = 2) => { a * 2; };
			test();
			`,
				expected: 4,
			},
		}

		runVmTests(t, tests)
	})
}

func TestCallingFunctionsWithoutArguments(t *testing.T) {
	t.Run("should evaluate calling functions without arguments", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let fivePlusTen = () => { 5 + 10; };
			fivePlusTen();
			`,
				expected: 15,
			},
			{
				input: `
			let one = () => { 1; };
			let two = () => { 2; };
			one() + two();
			`,
				expected: 3,
			},
			{
				input: `
			let a = () => { 1; };
			let b = () => { a() + 1; };
			let c = () => { b() + 1; };
			c();
			`,
				expected: 3,
			},
			{
				input: `
			let earlyExit = () => { return 99; 100; };
			earlyExit();
			`,
				expected: 99,
			},
			{
				input: `
			let earlyExit = () => { return 99; return 100; };
			earlyExit();
			`,
				expected: 99,
			},
		}

		runVmTests(t, tests)
	})
}

func TestCallingFunctionsWithArgumentsAndBindings(t *testing.T) {
	t.Run("should evaluate calling functions with arguments and bindings", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let identity = (a) => { a; };
			identity(4);
			`,
				expected: 4,
			},
			{
				input: `
			let sum = (a, b) => { a + b; };
			sum(1, 2);
			`,
				expected: 3,
			},
			{
				input: `
			let sum = (a, b) => {
				let c = a + b;
				c;
			};
			sum(1, 2);
			`,
				expected: 3,
			},
			{
				input: `
			let sum = (a, b) => {
				let c = a + b;
				c;
				return c;
			};
			sum(1, 2);
			`,
				expected: 3,
			},
			{
				input: `
				let sum = (a, b) => {
					let c = a + b;
					return c;
					c;
				};
				let outer = () => {
					sum(1, 2) + sum(3, 4);
				};
				outer();
				`,
				expected: 10,
			},
			{
				input: `
			let globalNum = 10;
			let sum = (a, b) => {
				let c = a + b;
				c + globalNum;
			};
			let outer = () => {
				sum(1, 2) + sum(3, 4) + globalNum;
			};
			outer() + globalNum;
			`,
				expected: 50,
			},
		}

		runVmTests(t, tests)
	})
}

func TestFunctionWithoutReturnValue(t *testing.T) {
	t.Run("should evaluate function without return value", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let noReturn = () => { };
			noReturn();
			`,
				expected: Null,
			},
			{
				input: `
			let noReturn = () => { };
			let noReturnTwo = () => { noReturn(); };
			noReturn();
			noReturnTwo();
			`,
				expected: Null,
			},
		}

		runVmTests(t, tests)
	})
}

func TestVariablePostfix(t *testing.T) {
	t.Run("should evaluate global variable increment postfix", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let mut a = 5;
			let b = a++;
			a;
			`,
				expected: 6,
			},
			{
				input: `
			let mut a = 5;
			let b = a++;
			b;
			`,
				expected: 5,
			},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate local variable increment postfix", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let test = () => {
				let mut b = 5;
				b++;
			};
			test();
			`,
				expected: 5,
			},
			{
				input: `
			let test = () => {
				let mut b = 5;
				b++;
				b;
			};
			test();
			`,
				expected: 6,
			},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate global variable increment postfix", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let mut a = 5;
			let b = a--;
			a;
			`,
				expected: 4,
			},
			{
				input: `
			let mut a = 5;
			let b = a--;
			b;
			`,
				expected: 5,
			},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate local variable decrement postfix", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let test = () => {
				let mut b = 5;
				b--;
			};
			test();
			`,
				expected: 5,
			},
			{
				input: `
			let test = () => {
				let mut b = 5;
				b--;
				b;
			};
			test();
			`,
				expected: 4,
			},
		}

		runVmTests(t, tests)
	})

}

func TestVariablePrefix(t *testing.T) {
	t.Run("should spread string to character array", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let a = "shark";
			[...a];
			`,
				expected: []string{"s", "h", "a", "r", "k"},
			},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate global variable decrement prefix", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let mut a = 5;
			let b = --a;
			a;
			`,
				expected: 4,
			},
			{
				input: `
			let mut a = 5;
			let b = --a;
			b;
			`,
				expected: 4,
			},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate global variable increment prefix", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let mut a = 5;
			let b = ++a;
			a;
			`,
				expected: 6,
			},
			{
				input: `
			let mut a = 5;
			let b = ++a;
			b;
			`,
				expected: 6,
			},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate local variable decrement prefix", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let test = () => {
				let mut b = 5;
				--b;
			};
			test();
			`,
				expected: 4,
			},
			{
				input: `
			let test = () => {
				let mut b = 5;
				--b;
				b;
			};
			test();
			`,
				expected: 4,
			},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate local variable increment prefix", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let test = () => {
				let mut b = 5;
				++b;
			};
			test();
			`,
				expected: 6,
			},
			{
				input: `
			let test = () => {
				let mut b = 5;
				++b;
				b;
			};
			test();
			`,
				expected: 6,
			},
		}

		runVmTests(t, tests)
	})

}

func TestCallingFunctionsWithBindings(t *testing.T) {
	t.Run("should evaluate calling functions with bindings", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let one = () => { let num = 1; num };
			one();
			`,
				expected: 1,
			},
			{
				input: `
			let oneAndTwo = () => { let one = 1; let two = 2; one + two; };
			oneAndTwo();
			`,
				expected: 3,
			},
			{
				input: `
			let oneAndTwo = () => { let one = 1; let two = 2; one + two; };
			let threeAndFour = () => { let three = 3; let four = 4; three + four; };
			oneAndTwo() + threeAndFour();
			`,
				expected: 10,
			},
			{
				input: `
			let firstFoobar = () => { let foobar = 50; foobar; };
			let secondFoobar = () => { let foobar = 100; foobar; };
			firstFoobar() + secondFoobar();
			`,
				expected: 150,
			},
			{
				input: `
			let globalSeed = 50;
			let minusOne = () => {
				let num = 1;
				globalSeed - num;
			}
			let minusTwo = () => {
				let num = 2;
				globalSeed - num;
			}
			minusOne() + minusTwo();
			`,
				expected: 97,
			},
		}

		runVmTests(t, tests)
	})
}

func TestFirstClassFunctions(t *testing.T) {
	t.Run("should evaluate first class functions", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let returnsOne = (): i64 => { 1; };
			let returnsOneReturner = (): func<()->i64> => { returnsOne; };
			returnsOneReturner()();
			`,
				expected: 1,
			},
			{
				input: `
			let returnsOneReturner = (): func<()->i64> => {
				let returnsOne = (): i64 => { 1; };
				returnsOne;
			};
			returnsOneReturner()();
			`,
				expected: 1,
			},
		}

		runVmTests(t, tests)
	})
}

func TestBuiltinFunctions(t *testing.T) {
	t.Run("should evaluate puts builtin functions", func(t *testing.T) {
		tests := []vmTestCase{
			{`puts("hello", "world!")`, Null},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate len builtin functions", func(t *testing.T) {
		tests := []vmTestCase{
			{`len("")`, 0},
			{`len("four")`, 4},
			{`len("hello world")`, 11},
			{`len((true, 2, "a"))`, 3},
			{`len([1, 2, 3])`, 3},
			{`len([])`, 0},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate first builtin functions", func(t *testing.T) {
		tests := []vmTestCase{
			{`first([1, 2, 3])`, 1},
			{`first([])`, Null},
			{`first((1, true, "a"))`, 1},
			{`first("hello")`, "h"},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate last builtin functions", func(t *testing.T) {
		tests := []vmTestCase{
			{`last([1, 2, 3])`, 3},
			{`last([])`, Null},
			{`last("hello")`, "o"},
			{`last((1, true, "a"))`, "a"},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate rest builtin functions", func(t *testing.T) {
		tests := []vmTestCase{
			{`rest([1, 2, 3])`, []int{2, 3}},
			{`rest([])`, Null},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate push builtin functions", func(t *testing.T) {
		tests := []vmTestCase{
			{`push([], 1)`, []int{1}},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate type builtin functions", func(t *testing.T) {
		tests := []vmTestCase{
			{`typeof(1)`, "i64"},
			{`typeof("hello")`, "string"},
			{`typeof([1, 2, 3])`, "array<i64>"},
			{`typeof((1, true, "a"))`, "tuple<i64,bool,string>"},
			{`typeof({1: 1})`, "hashmap<i64,i64>"},
			{`typeof(puts)`, "func<(...any)->null>"},
			{`typeof(typeof)`, "func<(any)->string>"},
			{`typeof(typeof(1))`, "string"},
		}

		runVmTests(t, tests)
	})
}

func TestClosures(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
		let newClosure = (a: i64): func<()->i64> => {
			(): i64 => { a; };
		};
		let closure = newClosure(99);
		closure();
		`,
			expected: 99,
		},
		{
			input: `
		let newAdder = (a: i64, b: i64): func<(i64)->i64> => {
			(c: i64): i64 => { a + b + c };
		};
		let adder = newAdder(1, 2);
		adder(8);
		`,
			expected: 11,
		},
		{
			input: `
		let newAdder = (a: i64, b: i64): func<(i64)->i64> => {
			let c = a + b;
			(d: i64): i64 => { c + d };
		};
		let adder = newAdder(1, 2);

		adder(8);
		`,
			expected: 11,
		},
		{
			input: `
			let newAdderOuter = (a: i64, b: i64): func<(i64)->func<(i64)->i64>> => {
				let c = a + b;
				(d: i64): func<(i64)->i64> => {
					let e = d + c;
					(f: i64): i64 => { e + f };
				};
			};
			let newAdderInner = newAdderOuter(1, 2);
			let adder = newAdderInner(3);
			adder(8);
			`,
			expected: 14,
		},
		{
			input: `
			let a = 1;
			let newAdderOuter = (b: i64): func<(i64)->func<(i64)->i64>> => {
				(c: i64): func<(i64)->i64> => {
					(d: i64): i64 => { a + b + c + d };
				};
			};
			let newAdderInner = newAdderOuter(2);
			let adder = newAdderInner(3);
			adder(8);
			`,
			expected: 14,
		},
		{
			input: `
			let newClosure = (a: i64, b: i64): func<()->i64> => {
				let one = () => { a; };
				let two = () => { b; };
				() => { one() + two(); };
			};
			let closure = newClosure(9, 90);
			closure();
			`,
			expected: 99,
		},
	}

	runVmTests(t, tests)
}

func TestRecursiveFunctions(t *testing.T) {
	t.Run("should evaluate recursive functions", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let countDown = (x) => {
				if (x == 0) {
					return 0;
				} else {
					countDown(x - 1);
				}
			};
			countDown(1);
			`,
				expected: 0,
			},
			{
				input: `
			let countDown = (x) => {
				if (x == 0) {
					return 0;
				} else {
					countDown(x - 1);
				}
			};
			let wrapper = () => {
				countDown(1);
			};
			wrapper();
			`,
				expected: 0,
			},
			{
				input: `
			let wrapper = () => {
				let countDown = (x) => {
					if (x == 0) {
						return 0;
					} else {
						countDown(x - 1);
					}
				};
				countDown(1);
			};
			wrapper();
			`,
				expected: 0,
			},
		}

		runVmTests(t, tests)
	})
}

func TestRecursiveFibonacci(t *testing.T) {
	t.Run("should evaluate recursive fibonacci", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let fibonacci = (x) => {
				if (x == 0) {
					return 0;
				} else {
					if (x == 1) {
						return 1;
					} else {
						fibonacci(x - 1) + fibonacci(x - 2);
					}
				}
			};
			fibonacci(50);
			`,
				expected: 12586269025,
			},
		}

		runVmTests(t, tests)
	})

	t.Run("should evaluate loop fibonacci", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
				let fibonacci = (number = 50) => {
					var a = 0;
					var b = 1;
					var c = 1;

					if (number == 0) {
						return a;
					}

					let mut i = 2;

					while(i <= number) {
						c = a + b
						a = b
						b = c
						i++;
					}

					return b;
				};

				fibonacci();
			`,
				expected: 12586269025,
			},
		}

		runVmTests(t, tests)
	})
}

func TestCache(t *testing.T) {
	t.Run("should get the result from the func when called twice", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			let fn = (x) => {
				return x+1;
			};
			fn(4) + fn(4);
			`,
				expected: 10,
			},
		}

		runVmTests(t, tests)
	})
}

func TestNullIfStatements(t *testing.T) {
	t.Run("should evaluate null when consequence or alternative is not an expression", func(t *testing.T) {
		tests := []vmTestCase{
			{
				input: `
			if (false) { 10 };
			`,
				expected: Null,
			},
			{
				input: `
			if (1 > 2) { 10 };
			`,
				expected: Null,
			},
			{
				input: `
			if (1 < 2) {  };
			`,
				expected: Null,
			},
			{
				input: `
			if (1 > 2) {  } else {  };
			`,
				expected: Null,
			},
			{
				input: `
			if (1 > 2) { 10 } else {  };
			`,
				expected: Null,
			},
			{
				input: `
			if (true) { let a = 1; };
			`,
				expected: Null,
			},
		}

		runVmTests(t, tests)
	})
}

func testExpectedObject(t *testing.T, expected interface{}, actual object.Object) {
	t.Helper()

	switch expected := expected.(type) {
	case int:
		if err := testIntegerObject(int64(expected), actual); err != nil {
			t.Fatalf("testIntegerObject failed: %s", err)
		}
	case bool:
		if err := testBooleanObject(expected, actual); err != nil {
			t.Fatalf("testBooleanObject failed: %s", err)
		}
	case *object.Null:
		if actual != Null {
			t.Fatalf("object is not NULL. got=%T (%+v)", actual, actual)
		}
	case string:
		if err := testStringObject(expected, actual); err != nil {
			t.Fatalf("testStringObject failed: %s", err)
		}
	case object.Tuple:
		tuple, ok := actual.(*object.Tuple)
		if !ok {
			t.Fatalf("object is not Tuple. got=%T (%+v)", actual, actual)

			return
		}

		if len(tuple.Elements) != len(expected.Elements) {
			t.Fatalf("wrong number of elements. want=%d, got=%d", len(expected.Elements), len(tuple.Elements))

			return
		}

		for i, expectedElem := range expected.Elements {
			if err := testIntegerObject(int64(expectedElem.(*object.Int64).Value), tuple.Elements[i]); err != nil {
				t.Fatalf("testIntegerObject failed: %s", err)
			}
		}
	case []int:
		array, ok := actual.(*object.Array)
		if !ok {
			t.Fatalf("object is not Array. got=%T (%+v)", actual, actual)

			return
		}
		if len(array.Elements) != len(expected) {
			t.Fatalf("wrong number of elements. want=%d, got=%d", len(expected), len(array.Elements))

			return
		}
		for i, expectedElem := range expected {
			if err := testIntegerObject(int64(expectedElem), array.Elements[i]); err != nil {
				t.Fatalf("testIntegerObject failed: %s", err)
			}
		}
	case map[object.HashKey]int64:
		hash, ok := actual.(*object.Hash)
		if !ok {
			t.Fatalf("object is not Hash. got=%T (%+v)", actual, actual)

			return
		}
		if len(hash.Pairs) != len(expected) {
			t.Fatalf("wrong number of elements. want=%d, got=%d", len(expected), len(hash.Pairs))

			return
		}
		for expectedKey, expectedValue := range expected {
			pair, ok := hash.Pairs[expectedKey]
			if !ok {
				t.Fatalf("no pair for given key in Pairs")

				return
			}
			if err := testIntegerObject(expectedValue, pair.Value); err != nil {
				t.Fatalf("testIntegerObject failed: %s", err)
			}
		}
	case *object.Error:
		errObj, ok := actual.(*object.Error)
		if !ok {
			t.Fatalf("object is not Error. got=%T (%+v)", actual, actual)

			return
		}
		if errObj.Message != expected.Message {
			t.Fatalf("wrong error message. expected=%q, got=%q", expected.Message, errObj.Message)

			return
		}
		t.Fatalf("error: %s", errObj.Message)
	}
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

func testBooleanObject(expected bool, actual object.Object) error {
	result, ok := actual.(*object.Boolean)
	if !ok {
		return fmt.Errorf("object is not Boolean. got=%T (%+v)", actual, actual)
	}
	if result.Value != expected {
		return fmt.Errorf("object has wrong value. got=%t, want=%t", result.Value, expected)
	}

	return nil
}

func regressionCompileVM(t *testing.T, input string) *VM {
	t.Helper()
	p := parser.New(lexer.New(&input))
	prog := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("parser diagnostics for %q: %+v", input, p.Errors())
	}
	c := compiler.New()
	if err, stopped := c.Compile(prog); err != nil || stopped {
		t.Fatalf("compile %q: %+v, stopped=%v", input, err, stopped)
	}
	return NewDefault(c.Bytecode())
}

func TestRegressionVMPrograms(t *testing.T) {
	tests := []struct {
		name, input string
		want        interface{}
	}{
		{"negative integer division", "-7 / 3", -2}, {"power zero", "9 ** 0", 1},
		{"power integer precision", "3 ** 20", 3486784401},
		{"compound assignment order", "let mut n = 2; n *= 3 + 4; n;", 14},
		{"postfix and prefix", "let mut n = 4; let a = n++; let b = ++n; a * 100 + b * 10 + n;", 466},
		{"nested arrays", "[[10, 20], [30, 40]][1][0]", 30},
		{"tuple ordering", "let (a, b, c) = (2, 4, 8); a * 100 + b * 10 + c;", 248},
		{"hash update", `let mut h = {"a": 1}; h["a"] = 8; h["a"];`, 8},
		{"hash missing", `{"a": 1}["missing"]`, Null},
		{"string concatenation", `"ab" + "" + "cd"`, "abcd"},
		{"negative index", "[1, 2][-1]", Null},
		{"empty array index", "[][0]", Null},
		{"tuple upper bound", "(1, 2)[2]", Null},
		{"empty string index", `""[0]`, Null},
		{"descending singleton range", "let a = 4..4; a[0];", 4},
		{"range crosses zero", "let a = -2..2; a[3];", 1},
		{"zero iteration loop", "let mut n = 7; while (false) { n++; } n;", 7},
		{"nested loop", "let mut i = 0; let mut j = 0; let mut sum = 0; while (i < 3) { j = 0; while (j < 4) { sum += 1; j++; } i++; } sum;", 12},
		{"return from conditional", "let f = (a: i64): i64 => { if (a > 0) { return 7; }; return 9; }; f(1) + f(0);", 16},
		{"distinct closure environments", "let make = (a: i64): func<(i64)->i64> => { (b: i64): i64 => { a + b; }; }; let f = make(10); let g = make(20); f(1) * 100 + g(1);", 1121},
		{"global mutation must invalidate cache", "let mut n = 10; let f = (): i64 => { n; }; let before = f(); n = 20; before * 100 + f();", 1020},
		{"cached call must preserve side effects", "let mut n = 0; let f = (): i64 => { n++; n; }; f(); f(); n;", 2},
		{"default after explicit argument", "let f = (x = 5) => { x; }; let firstResult = f(9); let secondResult = f(); firstResult * 100 + secondResult;", 905},
		{"two defaults after full call", "let f = (x = 2, y = 3) => { x * 10 + y; }; let before = f(7, 8); let after = f(); before * 100 + after;", 7823},
		{"unicode string index", `"árvíz"[0]`, "á"},
		{"unicode index after ascii", `"a🐟b"[1]`, "🐟"},
		{"unicode index at logical end", `"é"[1]`, Null},
		{"less than evaluation order", "let mut n = 0; n++ < n++", true},
		{"less equal evaluation order", "let mut n = 0; n++ <= n++", true},
		{"and short circuit", "false && (1 / 0 == 0)", false},
		{"or short circuit", "true || (1 / 0 == 0)", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("unexpected panic: %v", r)
				}
			}()
			machine := regressionCompileVM(t, tt.input)
			if err := machine.Run(); err != nil {
				t.Fatalf("runtime error: %+v", err)
			}
			testExpectedObject(t, tt.want, machine.LastPoppedStackElem())
		})
	}
}

func TestRegressionVMRuntimeErrors(t *testing.T) {
	tests := []struct {
		name, input string
		want        exception.SharkErrorCode
	}{
		{"computed zero divisor", "let z = 2 - 2; 7 / z;", exception.SharkErrorDivisionByZero},
		{"wrong arithmetic type", `let f = (a, b) => { a + b; }; f(1, "x");`, exception.SharkErrorMismatchedTypes},
		{"array index wrong type", `let f = (i) => { [1][i]; }; f("x");`, exception.SharkErrorNonIndexable},
		{"scalar index", "let f = (a) => { a[0]; }; f(5);", exception.SharkErrorNonIndexable},
		{"array write upper bound", "let mut a = [1]; a[1] = 2;", exception.SharkErrorIndexOutOfBounds},
		{"array write negative", "let mut a = [1]; a[-1] = 2;", exception.SharkErrorIndexOutOfBounds},
		{"nonhashable key", "let f = (k) => { {k: 2}; }; f([1]);", exception.SharkErrorNonHashable},
		{"nonhashable lookup", `let f = (k) => { {"x": 1}[k]; }; f([1]);`, exception.SharkErrorNonHashable},
		{"string minus", `let f = (a, b) => { a - b; }; f("a", "b");`, exception.SharkErrorUnknownStringOperator},
		{"local decrement nonnumber", `let f = (n) => { let mut x = n; x--; }; f("x");`, exception.SharkErrorNonNumberDecrement},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("runtime panic instead of SharkError: %v", r)
				}
			}()
			machine := regressionCompileVM(t, tt.input)
			err := machine.Run()
			if err == nil {
				t.Fatalf("wanted runtime error %v", tt.want)
			}
			if err.ErrCode != tt.want {
				t.Errorf("got error code %v, want %v (%+v)", err.ErrCode, tt.want, err)
			}
		})
	}
}

func TestCompilerVMOperatorAgreement(t *testing.T) {
	operands := []struct {
		name, source string
		value        object.Object
	}{
		{"i64", "2", &object.Int64{Value: 2}},
		{"double", "1.5", &object.Double{Value: 1.5}},
		{"bool", "true", True},
		{"string", `"a"`, &object.String{Value: "a"}},
		{"array", "[1]", &object.Array{Elements: []object.Object{&object.Int64{Value: 1}}}},
	}
	operators := []struct {
		text string
		op   code.Opcode
	}{
		{"+", code.OpAdd}, {"-", code.OpSub}, {"*", code.OpMul}, {"/", code.OpDiv}, {"**", code.OpPower},
		{"==", code.OpEqual}, {"!=", code.OpNotEqual}, {"<", code.OpLessThan}, {"<=", code.OpLessThanEqual},
		{">", code.OpGreaterThan}, {">=", code.OpGreaterThanEqual}, {"&&", code.OpAnd}, {"||", code.OpOr}, {"..", code.OpRange},
	}
	for _, operator := range operators {
		for _, left := range operands {
			for _, right := range operands {
				t.Run(left.name+operator.text+right.name, func(t *testing.T) {
					input := left.source + " " + operator.text + " " + right.source + ";"
					p := parser.New(lexer.New(&input))
					program := p.ParseProgram()
					if len(p.Errors()) != 0 {
						t.Fatalf("parser diagnostics for %q: %+v", input, p.Errors())
					}
					c := compiler.New()
					compileErr, stopped := c.Compile(program)
					if stopped {
						t.Fatal("compilation stopped")
					}
					instructions := append(code.Instructions{}, code.Make(code.OpConstant, 0)...)
					instructions = append(instructions, code.Make(code.OpConstant, 1)...)
					instructions = append(instructions, code.Make(operator.op)...)
					instructions = append(instructions, code.Make(code.OpPop)...)
					bc := &bytecode.Bytecode{Instructions: instructions, Constants: []object.Object{left.value, right.value}}
					conf := config.NewDefaultVmConf()
					conf.GlobalsSize = 8
					conf.StackSize = 16
					conf.MaxFrames = 4
					runtimeErr := New(bc, &conf).Run()
					if (compileErr == nil) != (runtimeErr == nil) {
						t.Fatalf("%q: compiler error=%+v, VM error=%+v", input, compileErr, runtimeErr)
					}
				})
			}
		}
	}
}

func TestRegressionVMStackBalance(t *testing.T) {
	tests := []struct{ name, input string }{
		{"straight line", "1; 2; 3;"},
		{"ordinary call", "let f = (x) => { x; }; f(1); f(2);"},
		{"loop body expression", "let mut n = 0; while (n < 20) { n++; } n;"},
		{"loop body assignment", "let mut n = 0; while (n < 20) { n = n + 1; } n;"},
		{"provided default", "let f = (x = 2) => { x; }; f(9);"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := regressionCompileVM(t, tt.input)
			if err := m.Run(); err != nil {
				t.Fatalf("runtime error: %+v", err)
			}
			if m.sp != 0 || m.framesIndex != 1 {
				t.Errorf("unbalanced VM: sp=%d frames=%d, want sp=0 frames=1", m.sp, m.framesIndex)
			}
		})
	}
}

func TestRegressionVMRangeLimits(t *testing.T) {
	tests := []struct {
		name       string
		start, end int64
		want       []int64
	}{
		{"ordinary ascending", -1, 1, []int64{-1, 0, 1}}, {"ordinary descending", 1, -1, []int64{1, 0, -1}},
		{"max singleton", 9223372036854775807, 9223372036854775807, []int64{9223372036854775807}},
		{"max endpoint", 9223372036854775806, 9223372036854775807, []int64{9223372036854775806, 9223372036854775807}},
		{"min descending endpoint", -9223372036854775807, -9223372036854775808, []int64{-9223372036854775807, -9223372036854775808}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("valid small range panicked: %v", r)
				}
			}()
			bc := &bytecode.Bytecode{Instructions: regressionInstructions(code.Make(code.OpConstant, 0), code.Make(code.OpConstant, 1), code.Make(code.OpRange), code.Make(code.OpPop)), Constants: []object.Object{&object.Int64{Value: tt.start}, &object.Int64{Value: tt.end}}}
			m := NewDefault(bc)
			if err := m.Run(); err != nil {
				t.Fatalf("run: %+v", err)
			}
			a, ok := m.LastPoppedStackElem().(*object.Array)
			if !ok || len(a.Elements) != len(tt.want) {
				t.Fatalf("bad range: %+v", m.LastPoppedStackElem())
			}
			for i, w := range tt.want {
				got, ok := a.Elements[i].(*object.Int64)
				if !ok || got.Value != w {
					t.Errorf("element %d = %+v want %d", i, a.Elements[i], w)
				}
			}
		})
	}
}

func TestRegressionVMMalformedBytecode(t *testing.T) {
	tests := []struct {
		name string
		ins  code.Instructions
	}{
		{"unknown opcode", code.Instructions{255}}, {"truncated constant", code.Instructions{byte(code.OpConstant), 0}},
		{"missing constant", code.Make(code.OpConstant, 0)}, {"pop empty stack", code.Make(code.OpPop)},
		{"binary operation empty stack", code.Make(code.OpAdd)}, {"invalid global index", code.Make(code.OpGetGlobal, 65535)},
		{"main frame bare return", code.Make(code.OpReturn)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("malformed bytecode panicked: %v", r)
				}
			}()
			conf := config.NewDefaultVmConf()
			conf.GlobalsSize = 8
			m := New(&bytecode.Bytecode{Instructions: tt.ins}, &conf)
			if err := m.Run(); err == nil {
				t.Error("malformed bytecode accepted without runtime error")
			}
		})
	}
}

func TestRegressionVMStackLimits(t *testing.T) {
	tests := []struct {
		name     string
		ins      code.Instructions
		capacity int
	}{
		{"operand stack overflow", regressionInstructions(code.Make(code.OpTrue), code.Make(code.OpFalse)), 1},
		{"array construction at capacity", regressionInstructions(code.Make(code.OpTrue), code.Make(code.OpFalse), code.Make(code.OpArray, 2), code.Make(code.OpPop)), 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := config.NewDefaultVmConf()
			conf.StackSize = tt.capacity
			m := New(&bytecode.Bytecode{Instructions: tt.ins}, &conf)
			err := m.Run()
			if tt.capacity == 1 {
				if err == nil || err.ErrCode != exception.SharkErrorVMStackOverflow {
					t.Errorf("wanted stack overflow, got %+v", err)
				}
			} else if err != nil {
				t.Errorf("unexpected stack error: %+v", err)
			}
		})
	}
}

func TestRegressionVMCacheClosureIdentity(t *testing.T) {
	tests := []struct {
		name        string
		args        []object.Object
		left, right int64
	}{
		{"zero arguments", nil, 1, 2},
		{"same argument", []object.Object{&object.Int64{Value: 42}}, 1, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewDefault(&bytecode.Bytecode{})
			fn := &object.CompiledFunction{}
			a := &object.Closure{Fn: fn, Free: []object.Object{&object.Int64{Value: tt.left}}}
			b := &object.Closure{Fn: fn, Free: []object.Object{&object.Int64{Value: tt.right}}}
			ka, ca := m.createCacheKey(a, tt.args)
			kb, cb := m.createCacheKey(b, tt.args)
			if ca && cb && ka == kb {
				t.Errorf("closures with distinct captured values share cache key %q", ka)
			}
		})
	}
}

func TestRangeAllocationLimit(t *testing.T) {
	const limit = 1 << 20
	tests := []struct {
		name       string
		start, end int64
		wantLen    int
		wantError  bool
	}{
		{"min singleton", -9223372036854775808, -9223372036854775808, 1, false},
		{"max singleton", 9223372036854775807, 9223372036854775807, 1, false},
		{"at allocation limit", 0, limit - 1, limit, false},
		{"descending at allocation limit", limit - 1, 0, limit, false},
		{"one beyond allocation limit", 0, limit, 0, true},
		{"descending beyond allocation limit", limit, 0, 0, true},
		{"ascending huge", -9223372036854775808, 9223372036854775807, 0, true},
		{"descending huge", 9223372036854775807, -9223372036854775808, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ins code.Instructions
			for _, instruction := range [][]byte{
				code.Make(code.OpConstant, 0), code.Make(code.OpConstant, 1),
				code.Make(code.OpRange), code.Make(code.OpPop),
			} {
				ins = append(ins, instruction...)
			}
			machine := NewDefault(&bytecode.Bytecode{
				Instructions: ins,
				Constants:    []object.Object{&object.Int64{Value: tt.start}, &object.Int64{Value: tt.end}},
			})
			err := machine.Run()
			if tt.wantError {
				if err == nil || err.ErrCode != exception.SharkErrorVMStackOverflow {
					t.Fatalf("expected range allocation error, got %+v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected runtime error: %+v", err)
			}
			got, ok := machine.LastPoppedStackElem().(*object.Array)
			if !ok || len(got.Elements) != tt.wantLen {
				t.Fatalf("expected range with %d elements, got %T", tt.wantLen, machine.LastPoppedStackElem())
			}
			step := int64(1)
			if tt.start > tt.end {
				step = -1
			}
			for i, element := range got.Elements {
				want := tt.start + int64(i)*step
				value, ok := element.(*object.Int64)
				if !ok || value.Value != want {
					t.Fatalf("element %d = %v, want %d", i, element, want)
				}
			}
			if machine.sp != 0 || machine.framesIndex != 1 {
				t.Errorf("unbalanced VM: sp=%d frames=%d", machine.sp, machine.framesIndex)
			}
		})
	}
}

func regressionInstructions(parts ...[]byte) code.Instructions {
	var result code.Instructions
	for _, part := range parts {
		result = append(result, part...)
	}
	return result
}

func TestDefaultFrameReuse(t *testing.T) {
	tests := []struct {
		name          string
		first, second []int
		want          int64
	}{
		{"both supplied then omitted", []int{7, 8}, nil, 23},
		{"both supplied then one supplied", []int{7, 8}, []int{4}, 43},
		{"omitted then both supplied", nil, []int{7, 8}, 78},
		{"one supplied then omitted", []int{9}, nil, 23},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Function: f(x=2,y=3) { return x*10+y }
			fn := &object.CompiledFunction{NumLocals: 2, NumParameters: 2, NumDefaults: 2, Instructions: regressionInstructions(
				code.Make(code.OpConstant, 0), code.Make(code.OpSetLocalDefault, 0), code.Make(code.OpConstant, 1), code.Make(code.OpSetLocalDefault, 1),
				code.Make(code.OpGetLocal, 0), code.Make(code.OpConstant, 2), code.Make(code.OpMul), code.Make(code.OpGetLocal, 1), code.Make(code.OpAdd), code.Make(code.OpReturnValue))}
			constants := []object.Object{&object.Int64{Value: 2}, &object.Int64{Value: 3}, &object.Int64{Value: 10}, fn}
			ins := regressionInstructions(code.Make(code.OpClosure, 3, 0), code.Make(code.OpSetGlobal, 0))
			for _, args := range [][]int{tt.first, tt.second} {
				ins = append(ins, code.Make(code.OpGetGlobal, 0)...)
				for _, arg := range args {
					constants = append(constants, &object.Int64{Value: int64(arg)})
					ins = append(ins, code.Make(code.OpConstant, len(constants)-1)...)
				}
				ins = append(ins, regressionInstructions(code.Make(code.OpCall, len(args)), code.Make(code.OpPop))...)
			}
			m := NewDefault(&bytecode.Bytecode{Instructions: ins, Constants: constants})
			if err := m.Run(); err != nil {
				t.Fatalf("runtime: %+v", err)
			}
			got, ok := m.LastPoppedStackElem().(*object.Int64)
			if !ok || got.Value != tt.want {
				t.Fatalf("got %v, want %d", got, tt.want)
			}
			if m.sp != 0 || m.framesIndex != 1 {
				t.Errorf("unbalanced stack=%d frames=%d", m.sp, m.framesIndex)
			}
		})
	}
}

func TestCacheEligibility(t *testing.T) {
	tests := []struct {
		name       string
		ins        code.Instructions
		free, args []object.Object
		want       bool
	}{
		{"pure scalar", regressionInstructions(code.Make(code.OpGetLocal, 0), code.Make(code.OpReturnValue)), nil, []object.Object{&object.Int64{Value: 1}}, true},
		{"captured value", regressionInstructions(code.Make(code.OpGetFree, 0), code.Make(code.OpReturnValue)), []object.Object{&object.Int64{Value: 1}}, nil, false},
		{"global read", regressionInstructions(code.Make(code.OpGetGlobal, 0), code.Make(code.OpReturnValue)), nil, nil, false},
		{"global write", regressionInstructions(code.Make(code.OpTrue), code.Make(code.OpSetGlobal, 0), code.Make(code.OpReturn)), nil, nil, false},
		{"mutable result", regressionInstructions(code.Make(code.OpArray, 0), code.Make(code.OpReturnValue)), nil, nil, false},
		{"mutable argument", regressionInstructions(code.Make(code.OpGetLocal, 0), code.Make(code.OpReturnValue)), nil, []object.Object{&object.Array{}}, false},
		{"builtin call", regressionInstructions(code.Make(code.OpGetBuiltin, 1), code.Make(code.OpCall, 0), code.Make(code.OpReturnValue)), nil, nil, false},
		{"self recursion", regressionInstructions(code.Make(code.OpCurrentClosure), code.Make(code.OpGetLocal, 0), code.Make(code.OpCall, 1), code.Make(code.OpReturnValue)), nil, []object.Object{&object.Int64{Value: 1}}, true},
		{"truncated instruction", code.Instructions{byte(code.OpConstant)}, nil, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewDefault(&bytecode.Bytecode{})
			fn := &object.Closure{Fn: &object.CompiledFunction{Instructions: tt.ins, NumLocals: len(tt.args), NumParameters: len(tt.args)}, Free: tt.free}
			key, ok := m.createCacheKey(fn, tt.args)
			if ok != tt.want || (ok && key == "") {
				t.Errorf("cacheable=%v key=%q, want %v", ok, key, tt.want)
			}
		})
	}
}

func TestCallLocalBounds(t *testing.T) {
	tests := []struct {
		name                            string
		locals, params, defaults, stack int
	}{
		{"locals exceed stack", 100, 0, 0, 8},
		{"negative locals", -1, 0, 0, 8},
		{"defaults exceed parameters", 0, 0, 1, 8},
		{"function missing return", 0, 0, 0, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn := &object.CompiledFunction{NumLocals: tt.locals, NumParameters: tt.params, NumDefaults: tt.defaults}
			bc := &bytecode.Bytecode{Constants: []object.Object{fn}, Instructions: regressionInstructions(code.Make(code.OpClosure, 0, 0), code.Make(code.OpCall, 0), code.Make(code.OpPop))}
			conf := config.NewDefaultVmConf()
			conf.StackSize = tt.stack
			if err := New(bc, &conf).Run(); err == nil {
				t.Fatal("expected controlled runtime failure")
			}
		})
	}
}

func TestCoreVMBytecode(t *testing.T) {
	intObj := func(n int64) object.Object { return &object.Int64{Value: n} }
	m := code.Make
	closure := &object.CompiledFunction{NumLocals: 1, NumParameters: 1, Instructions: regressionInstructions(m(code.OpGetFree, 0), m(code.OpGetLocal, 0), m(code.OpAdd), m(code.OpReturnValue))}
	readGlobal := &object.CompiledFunction{Instructions: regressionInstructions(m(code.OpGetGlobal, 0), m(code.OpReturnValue))}
	incrementGlobal := &object.CompiledFunction{Instructions: regressionInstructions(m(code.OpIncrementGlobal, 0), m(code.OpGetGlobal, 0), m(code.OpReturnValue))}
	tests := []struct {
		name         string
		constants    []object.Object
		instructions code.Instructions
		want         int64
	}{
		{"closures with different captures", []object.Object{intObj(10), intObj(20), intObj(1), intObj(100), closure}, regressionInstructions(
			m(code.OpConstant, 0), m(code.OpClosure, 4, 1), m(code.OpSetGlobal, 0),
			m(code.OpConstant, 1), m(code.OpClosure, 4, 1), m(code.OpSetGlobal, 1),
			m(code.OpGetGlobal, 0), m(code.OpConstant, 2), m(code.OpCall, 1), m(code.OpConstant, 3), m(code.OpMul),
			m(code.OpGetGlobal, 1), m(code.OpConstant, 2), m(code.OpCall, 1), m(code.OpAdd), m(code.OpPop)), 1121},
		{"global change invalidates result", []object.Object{intObj(10), intObj(20), readGlobal}, regressionInstructions(
			m(code.OpConstant, 0), m(code.OpSetGlobal, 0), m(code.OpClosure, 2, 0), m(code.OpSetGlobal, 1),
			m(code.OpGetGlobal, 1), m(code.OpCall, 0), m(code.OpPop), m(code.OpConstant, 1), m(code.OpSetGlobal, 0),
			m(code.OpGetGlobal, 1), m(code.OpCall, 0), m(code.OpPop)), 20},
		{"repeated calls preserve side effects", []object.Object{intObj(0), incrementGlobal}, regressionInstructions(
			m(code.OpConstant, 0), m(code.OpSetGlobal, 0), m(code.OpClosure, 1, 0), m(code.OpSetGlobal, 1),
			m(code.OpGetGlobal, 1), m(code.OpCall, 0), m(code.OpPop), m(code.OpGetGlobal, 1), m(code.OpCall, 0), m(code.OpPop),
			m(code.OpGetGlobal, 0), m(code.OpPop)), 2},
		{"twenty loop iterations balance stack", []object.Object{intObj(0), intObj(20)}, regressionInstructions(
			m(code.OpConstant, 0), m(code.OpSetGlobal, 0), m(code.OpGetGlobal, 0), m(code.OpConstant, 1), m(code.OpLessThan),
			m(code.OpJumpNotTruthy, 26), m(code.OpGetGlobal, 0), m(code.OpIncrementGlobal, 0), m(code.OpPop), m(code.OpJump, 6),
			m(code.OpGetGlobal, 0), m(code.OpPop)), 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			machine := NewDefault(&bytecode.Bytecode{Constants: tt.constants, Instructions: tt.instructions})
			if err := machine.Run(); err != nil {
				t.Fatalf("runtime error: %+v", err)
			}
			got, ok := machine.LastPoppedStackElem().(*object.Int64)
			if !ok || got.Value != tt.want {
				t.Fatalf("got %v, want %d", got, tt.want)
			}
			if machine.sp != 0 || machine.framesIndex != 1 {
				t.Errorf("unbalanced stack=%d frames=%d", machine.sp, machine.framesIndex)
			}
		})
	}
}

func TestDoubleBytecode(t *testing.T) {
	tests := []struct {
		name        string
		op          code.Opcode
		left, right float64
		want        interface{}
	}{
		{"add", code.OpAdd, 1.25, 2.5, 3.75},
		{"sub", code.OpSub, 1.25, 2.5, -1.25},
		{"mul", code.OpMul, 1.25, 2.0, 2.5},
		{"div", code.OpDiv, 5.0, 2.0, 2.5},
		{"power", code.OpPower, 9.0, 0.5, 3.0},
		{"equal", code.OpEqual, 1.25, 1.25, true},
		{"not equal", code.OpNotEqual, 1.25, 2.5, true},
		{"greater", code.OpGreaterThan, 2.5, 1.25, true},
		{"greater equal", code.OpGreaterThanEqual, 2.5, 2.5, true},
		{"less", code.OpLessThan, 1.25, 2.5, true},
		{"less equal", code.OpLessThanEqual, 2.5, 1.25, false},
		{"signed zero", code.OpEqual, math.Copysign(0, -1), 0, true},
		{"NaN", code.OpEqual, math.NaN(), math.NaN(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ins code.Instructions
			for _, i := range [][]byte{code.Make(code.OpConstant, 0), code.Make(code.OpConstant, 1), code.Make(tt.op), code.Make(code.OpPop)} {
				ins = append(ins, i...)
			}
			m := NewDefault(&bytecode.Bytecode{Instructions: ins, Constants: []object.Object{&object.Double{Value: tt.left}, &object.Double{Value: tt.right}}})
			if err := m.Run(); err != nil {
				t.Fatal(err)
			}
			got := m.LastPoppedStackElem()
			switch want := tt.want.(type) {
			case float64:
				if d, ok := got.(*object.Double); !ok || d.Value != want {
					t.Fatalf("want %v, got %+v", want, got)
				}
			case bool:
				if b, ok := got.(*object.Boolean); !ok || b.Value != want {
					t.Fatalf("want %v, got %+v", want, got)
				}
			}
			if m.sp != 0 || m.framesIndex != 1 {
				t.Fatalf("unbalanced VM: sp=%d frames=%d", m.sp, m.framesIndex)
			}
		})
	}
	t.Run("division by zero", func(t *testing.T) {
		ins := append(code.Instructions(code.Make(code.OpConstant, 0)), code.Make(code.OpConstant, 1)...)
		ins = append(ins, code.Make(code.OpDiv)...)
		m := NewDefault(&bytecode.Bytecode{Instructions: ins, Constants: []object.Object{&object.Double{Value: 1}, &object.Double{Value: 0}}})
		if err := m.Run(); err == nil || err.ErrCode != exception.SharkErrorDivisionByZero {
			t.Fatalf("expected division by zero, got %+v", err)
		}
	})
}

func TestDoubleMutationBytecode(t *testing.T) {
	tests := []struct {
		name  string
		op    code.Opcode
		local bool
		want  float64
	}{
		{"increment global", code.OpIncrementGlobal, false, 2.25},
		{"decrement global", code.OpDecrementGlobal, false, 0.25},
		{"increment local", code.OpIncrementLocal, true, 2.25},
		{"decrement local", code.OpDecrementLocal, true, 0.25},
	}
	concat := func(parts ...[]byte) code.Instructions {
		var ins code.Instructions
		for _, part := range parts {
			ins = append(ins, part...)
		}
		return ins
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			constant := &object.Double{Value: 1.25}
			constants := []object.Object{constant}
			var ins code.Instructions
			if tt.local {
				fn := &object.CompiledFunction{NumLocals: 1, Instructions: concat(code.Make(code.OpConstant, 0), code.Make(code.OpSetLocal, 0), code.Make(tt.op, 0), code.Make(code.OpGetLocal, 0), code.Make(code.OpReturnValue))}
				constants = append(constants, fn)
				ins = concat(code.Make(code.OpClosure, 1, 0), code.Make(code.OpCall, 0), code.Make(code.OpPop))
			} else {
				ins = concat(code.Make(code.OpConstant, 0), code.Make(code.OpSetGlobal, 0), code.Make(tt.op, 0), code.Make(code.OpGetGlobal, 0), code.Make(code.OpPop))
			}
			m := NewDefault(&bytecode.Bytecode{Instructions: ins, Constants: constants})
			if err := m.Run(); err != nil {
				t.Fatal(err)
			}
			if d, ok := m.LastPoppedStackElem().(*object.Double); !ok || d.Value != tt.want {
				t.Fatalf("want %v, got %+v", tt.want, m.LastPoppedStackElem())
			}
			if constant.Value != 1.25 {
				t.Fatal("constant pool was mutated")
			}
			if m.sp != 0 || m.framesIndex != 1 {
				t.Fatalf("unbalanced VM: sp=%d frames=%d", m.sp, m.framesIndex)
			}
		})
	}
}

func TestDoubleCacheKey(t *testing.T) {
	tests := []struct {
		a, b object.Object
		same bool
	}{
		{&object.Double{Value: 1.25}, &object.Double{Value: 1.25}, true},
		{&object.Double{Value: 1.25}, &object.Double{Value: math.Nextafter(1.25, 2)}, false},
		{&object.Double{Value: 1}, &object.Int64{Value: 1}, false},
		{&object.Double{Value: 0}, &object.Double{Value: math.Copysign(0, -1)}, false},
	}
	for _, tt := range tests {
		a, aOK := cacheScalarKey(tt.a)
		b, bOK := cacheScalarKey(tt.b)
		if !aOK || !bOK || (a == b) != tt.same {
			t.Errorf("bad keys: %q, %q, want equal=%t", a, b, tt.same)
		}
	}
}

func TestDoubleExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{"2.5 + 1;", 3.5},
		{"3.5 + 2;", 5.5},
		{"-2 + 3.5;", 1.5},
		{"2 + -3.5;", -1.5},
		{"-2.5 + -3;", -5.5},
		{"0 + 2.5;", 2.5},
		{"2.5 + 0;", 2.5},
		{"2.0 + 3;", 5.0},
		{"2 + 3.0;", 5.0},
		{"-1.25 + 1.25;", 0.0},
		{"5 - 2.5;", 2.5},
		{"5.5 - 2;", 3.5},
		{"2 - 5.5;", -3.5},
		{"2.5 - 5;", -2.5},
		{"-2 - 3.5;", -5.5},
		{"-2.5 - 3;", -5.5},
		{"2 - -3.5;", 5.5},
		{"2.5 - -3;", 5.5},
		{"0 - 2.5;", -2.5},
		{"2.5 - 0;", 2.5},
		{"2.0 - 2;", 0.0},
		{"2 - 2.0;", 0.0},
		{"3.75 - 1.25;", 2.5},
		{"2 * 1.25;", 2.5},
		{"2.5 * 3;", 7.5},
		{"3 * 2.5;", 7.5},
		{"-2 * 1.25;", -2.5},
		{"-1.25 * 2;", -2.5},
		{"-2 * -1.25;", 2.5},
		{"-1.25 * -2;", 2.5},
		{"0 * 2.5;", 0.0},
		{"2.5 * 0;", 0.0},
		{"1 * 2.5;", 2.5},
		{"2.5 * 1;", 2.5},
		{"1.5 * 1.5;", 2.25},
		{"0.5 * 0.5;", 0.25},
		{"5 / 2.0;", 2.5},
		{"5.0 / 2;", 2.5},
		{"1 / 2.0;", 0.5},
		{"1.0 / 2;", 0.5},
		{"2 / 0.5;", 4.0},
		{"2.5 / 5;", 0.5},
		{"-5 / 2.0;", -2.5},
		{"-5.0 / 2;", -2.5},
		{"5 / -2.0;", -2.5},
		{"5.0 / -2;", -2.5},
		{"-5 / -2.0;", 2.5},
		{"-5.0 / -2;", 2.5},
		{"0 / 2.5;", 0.0},
		{"0.0 / 2;", 0.0},
		{"2.5 / 1;", 2.5},
		{"2 / 1.0;", 2.0},
		{"7.5 / 2.5;", 3.0},
		{"2 ** 3.0;", 8.0},
		{"2.0 ** 3;", 8.0},
		{"2.5 ** 2;", 6.25},
		{"4 ** 0.5;", 2.0},
		{"16 ** 0.25;", 2.0},
		{"2 ** -3.0;", 0.125},
		{"2.0 ** -3;", 0.125},
		{"0.5 ** 2;", 0.25},
		{"0.5 ** -2;", 4.0},
		{"2.5 ** 0;", 1.0},
		{"2 ** 0.0;", 1.0},
		{"0 ** 2.0;", 0.0},
		{"0.0 ** 2;", 0.0},
		{"0.0 ** 0.0;", 1.0},
		{"1 ** 100.5;", 1.0},
		{"1.0 ** 100;", 1.0},
		{"(-2) ** 3.0;", -8.0},
		{"(-2.0) ** 3;", -8.0},
		{"(-2) ** 4.0;", 16.0},
		{"(-2.0) ** 4;", 16.0},
		{"(-2.5) ** 2;", 6.25},
		{"(1 < 2.5) && (3.5 > 2);", true},
		{"(1 < 2.5) && (3.5 < 2);", false},
		{"(1 > 2.5) && (3.5 > 2);", false},
		{"(1 > 2.5) && (3.5 < 2);", false},
		{"(1 == 1.0) && (2.0 == 2);", true},
		{"(1 == 1.0) && (2.0 != 2);", false},
		{"true && (2.5 > 2);", true},
		{"false && (2.5 > 2);", false},
		{"(2.5 > 2) && true;", true},
		{"(2.5 > 2) && false;", false},
		{"(1 < 2.5) || (3.5 > 2);", true},
		{"(1 < 2.5) || (3.5 < 2);", true},
		{"(1 > 2.5) || (3.5 > 2);", true},
		{"(1 > 2.5) || (3.5 < 2);", false},
		{"(1 != 1.0) || (2.0 == 2);", true},
		{"(1 != 1.0) || (2.0 != 2);", false},
		{"true || (2.5 < 2);", true},
		{"false || (2.5 < 2);", false},
		{"(2.5 < 2) || true;", true},
		{"(2.5 < 2) || false;", false},
		{"!(1 == 1.0);", false},
		{"!(1 != 1.0);", true},
		{"!(1 < 2.5);", false},
		{"!(2.5 < 1);", true},
		{"!(2.5 > 1);", false},
		{"!(1 >= 1.5);", true},
		{"!(1.5 <= 1);", true},
		{"!!(1 == 1.0);", true},
		{"!!(1 > 2.5);", false},
		{"(1 < 2.5) && (3.5 > 2) && (4 == 4.0);", true},
		{"(1 < 2.5) && (3.5 > 2) && (4 != 4.0);", false},
		{"(1 > 2.5) || (3.5 < 2) || (4 == 4.0);", true},
		{"(1 > 2.5) || (3.5 < 2) || (4 != 4.0);", false},
		{"!((1 < 2.5) && (3.5 > 2));", false},
		{"!((1 > 2.5) || (3.5 < 2));", true},
		{"(1 < 2.5) && !(3.5 < 2);", true},
		{"(1 > 2.5) || !(3.5 > 2);", false},
		{"1 < 2.5 && 3.5 > 2;", true},
		{"1 > 2.5 || 3.5 > 2;", true},
		{"1 == 1.0 && 2.0 == 2;", true},
		{"1 != 1.0 || 2.0 == 2;", true},
		{"true || false && 1.0 > 2;", true},
		{"false && true || 2.5 > 2;", true},
		{"(true || false) && 1.0 > 2;", false},
		{"false && (true || 2.5 > 2);", false},
		{"0.1 + 0.1;", 0.2},
		{"0.5 + 0.25;", 0.75},
		{"0.1 * 10;", 1.0},
		{"10 * 0.1;", 1.0},
		{"1 / 3.0;", 0.3333333333333333},
		{"1.0 / 3;", 0.3333333333333333},
		{"0.00000001 + 0.00000001;", 0.00000002},
		{"0.00000001 * 2;", 0.00000002},
		{"0.00000001 / 2;", 0.000000005},
		{"1000000000 + 0.5;", 1000000000.5},
		{"1000000000.5 - 1000000000;", 0.5},
		{"1000000000 * 0.5;", 500000000.0},
		{"9007199254740991 == 9007199254740991.0;", true},
		{"9007199254740992 == 9007199254740992.0;", true},
		{"9007199254740992 + 1.0;", 9007199254740992.0},
		{"9007199254740992 + 2.0;", 9007199254740994.0},
		{"9223372036854775807 + 0.0;", 9223372036854775808.0},
		{"9007199254740993 == 9007199254740992.0;", false},
		{"9007199254740992.0 == 9007199254740993;", false},
		{"9007199254740993 != 9007199254740992.0;", true},
		{"9007199254740992.0 != 9007199254740993;", true},
		{"9007199254740993 > 9007199254740992.0;", true},
		{"9007199254740992.0 < 9007199254740993;", true},
		{"9007199254740993 <= 9007199254740992.0;", false},
		{"9007199254740992.0 >= 9007199254740993;", false},
		{"9223372036854775807 < 9223372036854775808.0;", true},
		{"9223372036854775807 == 9223372036854775808.0;", false},
		{"let mut x: double = 1.25; x = 3.5; x;", 3.5},
		{"let mut x = 1.25; x += 2.5; x *= 2.0; x -= 0.5; x /= 2.0; x;", 3.5},
		{"let mut x = 1.25; x++; x;", 2.25},
		{"let mut x = 1.25; --x;", 0.25},
		{"let mut x = 1.25; let old = x++; old;", 1.25},
		{"let f = (x: double): double => { x + 0.5; }; f(1.5);", 2.0},
		{"let f = (): double => { let mut x = 1.25; ++x; x--; x; }; f();", 1.25},
		{"let f = (x: double): double => { x + 0.5; }; f(1.25) + f(2.25);", 4.5},
		{"let a: array<double> = [1.25, 2.5]; a[1];", 2.5},
		{"let f = (x = 1.25): double => { x; }; f(2.5); f();", 1.25},
		{"let mut x = 0.0; while (x < 2.0) { x += 0.5; } x;", 2.0},
		{"typeof(34.5385);", "double"},
		{"5 / 2;", int64(2)},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := parser.New(lexer.New(&tt.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("parser errors: %+v", p.Errors())
			}
			c := compiler.New()
			if err, stopped := c.Compile(program); err != nil || stopped {
				t.Fatalf("compiler error: %+v, stopped=%t", err, stopped)
			}
			m := NewDefault(c.Bytecode())
			if err := m.Run(); err != nil {
				t.Fatalf("vm error: %+v", err)
			}
			got := m.LastPoppedStackElem()
			switch want := tt.expected.(type) {
			case float64:
				if d, ok := got.(*object.Double); !ok || d.Value != want {
					t.Fatalf("want double %v, got %+v", want, got)
				}
			case bool:
				if b, ok := got.(*object.Boolean); !ok || b.Value != want {
					t.Fatalf("want bool %v, got %+v", want, got)
				}
			case int64:
				if i, ok := got.(*object.Int64); !ok || i.Value != want {
					t.Fatalf("want i64 %v, got %+v", want, got)
				}
			case string:
				if s, ok := got.(*object.String); !ok || s.Value != want {
					t.Fatalf("want string %q, got %+v", want, got)
				}
			default:
				t.Fatalf("unsupported expected value %T", want)
			}
			if m.sp != 0 || m.framesIndex != 1 {
				t.Fatalf("unbalanced VM: sp=%d frames=%d", m.sp, m.framesIndex)
			}
		})
	}
}

func TestDoubleRuntimeErrors(t *testing.T) {
	tests := []struct {
		input string
		code  exception.SharkErrorCode
	}{
		{"1.0 / 0.0;", exception.SharkErrorDivisionByZero},
		{"1.0 / -0.0;", exception.SharkErrorDivisionByZero},
		{"let f = (a, b) => { a..b; }; f(1.0, 2.0);", exception.SharkErrorMismatchedTypes},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p := parser.New(lexer.New(&tt.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("parser errors: %+v", p.Errors())
			}
			c := compiler.New()
			if err, stopped := c.Compile(program); err != nil || stopped {
				t.Fatalf("compiler error: %+v, stopped=%t", err, stopped)
			}
			err := NewDefault(c.Bytecode()).Run()
			if err == nil || err.ErrCode != tt.code {
				t.Fatalf("expected runtime error %v, got %+v", tt.code, err)
			}
		})
	}
}

func TestStructExecution(t *testing.T) {
	const base = `type S struct<a:double=4.32,mut b:bool,c:i64?=10,>; `
	cases := []struct {
		name, input, want string
		runtimeError      bool
	}{
		{"named", base + `let x:S={b:true,a:23.56}; x.b;`, "true", false},
		{"default", base + `let x:S={1.25,true}; x.c;`, "10", false},
		{"explicit optional", base + `let x:S={1.25,true,42}; x.c;`, "42", false},
		{"mutation", base + `let x:S={1.25,true}; x.b=false; x.b;`, "false", false},
		{"typeof", base + `let x:S={1.25,true}; typeof(x);`, "struct<a:double?,b:bool,c:i64?>", false},
		{"no mut in typeof", `type S struct<mut a:i64>; let x:S={1}; typeof(x);`, "struct<a:i64>", false},
		{"empty", `type S struct<>; let x:S={}; typeof(x);`, "struct<>", false},
		{"named optional before required", `type S struct<a:i64?=7,b:bool>; let x:S={b:true}; x.a;`, "7", false},
		{"nested", `type A struct<mut a:i64>; type B struct<inner:A>; let x:B={inner:{1}}; x.inner.a=9; x.inner.a;`, "9", false},
		{"nested inferred", `type A struct<mut a>; type B struct<inner:A>; let x:B={inner:{1}}; x.inner.a=2; typeof(x);`, "struct<inner:struct<a:i64>>", false},
		{"independent instances", `type S struct<mut a:i64>; let x:S={1}; let y:S={2}; x.a=4; y.a;`, "2", false},
		{"fresh default", `type A struct<mut a:i64>; type B struct<inner:A?={1}>; let x:B={}; let y:B={}; x.inner.a=4; y.inner.a;`, "1", false},
		{"default arithmetic", `type S struct<a:i64?=2+3>; let x:S={}; x.a;`, "5", false},
		{"default lexical value", `let k=5; type S struct<a:i64?=k+1>; let x:S={}; x.a;`, "6", false},
		{"default comparison", `type S struct<a:bool?=2>1>; let x:S={}; x.a;`, "true", false},
		{"dynamic any", `type S struct<mut a:any>; let x:S={1}; x.a=true; x.a;`, "true", false},
		{"infer", `type S struct<mut a>; let x:S={1}; typeof(x);`, "struct<a:i64>", false},
		{"dynamic immutable", `type S struct<a:i64>; var x=S({1}); x.a=2;`, "", true},
		{"dynamic unknown field", `type S struct<a:i64>; var x=S({1}); x.b=2;`, "", true},
		{"dynamic wrong primitive", `type S struct<mut a:i64>; var x=S({1}); x.a=true;`, "", true},
		{"dynamic nonstruct", `var x=1; x.a;`, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tc.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("parse: %+v", p.Errors())
			}
			c := compiler.New()
			if err, stopped := c.Compile(program); err != nil || stopped {
				t.Fatalf("compile: %+v stopped=%v", err, stopped)
			}
			machine := NewDefault(c.Bytecode())
			err := machine.Run()
			if (err != nil) != tc.runtimeError {
				t.Fatalf("runtime error=%+v expected error=%v", err, tc.runtimeError)
			}
			if tc.runtimeError {
				return
			}
			got := machine.LastPoppedStackElem()
			if got == nil || got.Inspect() != tc.want {
				t.Fatalf("got=%v want=%q", got, tc.want)
			}
		})
	}
}

func TestStructBytecodeRoundTrip(t *testing.T) {
	serializer.RegisterTypes()
	input := `type S struct<mut a:i64,b:i64?=7>; let x:S={1}; x.a=3; x.a+x.b;`
	p := parser.New(lexer.New(&input))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	c := compiler.New()
	if err, stopped := c.Compile(program); err != nil || stopped {
		t.Fatal(err, stopped)
	}
	data, err := c.Bytecode().GobEncode()
	if err != nil {
		t.Fatal(err)
	}
	var restored bytecode.Bytecode
	if err := restored.GobDecode(data); err != nil {
		t.Fatal(err)
	}
	m := NewDefault(&restored)
	if err := m.Run(); err != nil {
		t.Fatal(err)
	}
	if got := m.LastPoppedStackElem(); got == nil || got.Inspect() != "10" {
		t.Fatal(got)
	}
}

func TestStructMalformedBytecode(t *testing.T) {
	cases := []struct {
		name      string
		ins       code.Instructions
		constants []object.Object
	}{
		{"truncated layout operand", code.Instructions{byte(code.OpStruct), 0, 1}, nil},
		{"missing layout", code.Make(code.OpStruct, 0, 0), nil},
		{"wrong constant kind", code.Make(code.OpStruct, 0, 0), []object.Object{&object.Int64{Value: 1}}},
		{"malformed layout", code.Make(code.OpStruct, 0, 0), []object.Object{&object.String{Value: "not a layout"}}},
		{"mismatched layout", code.Make(code.OpStruct, 0, 0), []object.Object{object.NewStructLayout(types.TSharkStruct{}, []int{1}, nil)}},
		{"get field underflow", code.Make(code.OpGetField, 0), []object.Object{&object.String{Value: "a"}}},
		{"set field underflow", code.Make(code.OpSetField, 0), []object.Object{&object.String{Value: "a"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewDefault(&bytecode.Bytecode{Instructions: tc.ins, Constants: tc.constants})
			if err := m.Run(); err == nil {
				t.Fatal("invalid instruction accepted")
			}
		})
	}
}

func TestThisExecution(t *testing.T) {
	cases := []struct {
		name, input, want string
		runtimeError      bool
	}{
		{"read", `type P struct<name,mut age,get?=()=>{this.name;}>; let p:P={"Peter",26}; p.get();`, "Peter", false},
		{"late read", `type S struct<mut a:i64,get?=()=>{this.a;}>; let x:S={1}; x.get(); x.a=5; x.get();`, "5", false},
		{"repeated mutation", `type S struct<mut a:i64,inc?=()=>{this.a=this.a+1;}>; let x:S={1}; x.inc(); x.inc(); x.a;`, "3", false},
		{"write", `type S struct<mut a:i64,set?=(v:i64)=>{this.a=v;}>; let x:S={1}; x.set(8); x.a;`, "8", false},
		{"two instances", `type S struct<mut a:i64,get?=()=>{this.a;}>; let x:S={1}; let y:S={2}; x.a=9; x.get()*10+y.get();`, "92", false},
		{"extracted method", `type S struct<mut a:i64,get?=()=>{this.a;}>; let x:S={1}; let f=x.get; x.a=4; f();`, "4", false},
		{"multiple methods", `type S struct<mut a:i64,get?=()=>{this.a;},set?=(v:i64)=>{this.a=v;}>; let x:S={1}; x.set(7); x.get();`, "7", false},
		{"method calls method", `type S struct<a:i64,first?=()=>{this.second();},second?=()=>{this.a;}>; let x:S={9}; x.first();`, "9", false},
		{"self method recursion", `type S struct<a:i64,f?=(n:i64):i64=>{if(n==0){return this.a;} return this.f(n-1);}>; let x:S={9}; x.f(3);`, "9", false},
		{"nested closure", `type S struct<a:i64,get?=()=>{let f=()=>{this.a;}; f();}>; let x:S={3}; x.get();`, "3", false},
		{"escaped nested closure", `type S struct<a:i64,get?=()=>{()=>{this.a;};}>; let x:S={3}; let f=x.get(); f();`, "3", false},
		{"forward named", `type S struct<get?=()=>{this.a;},a:i64>; let x:S={a:3}; x.get();`, "3", false},
		{"default field", `type S struct<get?=()=>{this.a;},a?=3>; let x:S={}; x.get();`, "3", false},
		{"bare receiver", `type S struct<a:i64,get?=()=>{this;}>; let x:S={4}; x.get().a;`, "4", false},
		{"explicit override", `type S struct<a:i64,get?=()=>{this.a;}>; let x:S={1,()=>{9;}}; x.get();`, "9", false},
		{"explicit bound method retains its receiver", `type S struct<a:i64,get?=()=>{this.a;}>; let x:S={1}; let y:S={2,x.get}; y.get();`, "1", false},
		{"no receiver", `type S struct<a:i64,get?=()=>{9;}>; let x:S={1}; x.get();`, "9", false},
		{"local capture", `let f=(offset:i64)=>{type S struct<a:i64,get?=()=>{offset+this.a;}>; let x:S={2}; x.get();}; f(5);`, "7", false},
		{"capture order", `let f=(offset:i64)=>{type S struct<a:i64,get?=()=>{this.a+offset;}>; let x:S={2}; x.get();}; f(5);`, "7", false},
		{"inferred runtime guard", `type S struct<mut a,set?=()=>{this.a=true;}>; let x:S={1}; x.set();`, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tc.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("parse: %+v", p.Errors())
			}
			c := compiler.New()
			if err, stopped := c.Compile(program); err != nil || stopped {
				t.Fatalf("compile: %+v stopped=%v", err, stopped)
			}
			machine := NewDefault(c.Bytecode())
			err := machine.Run()
			if (err != nil) != tc.runtimeError {
				t.Fatalf("runtime error=%+v expected error=%v", err, tc.runtimeError)
			}
			if tc.runtimeError {
				return
			}
			got := machine.LastPoppedStackElem()
			if got == nil || got.Inspect() != tc.want {
				t.Fatalf("got=%v want=%q", got, tc.want)
			}
		})
	}
}

func TestThisBytecodeRoundTrip(t *testing.T) {
	serializer.RegisterTypes()
	input := `type S struct<mut a:i64,get?=()=>{this.a;}>; let x:S={1}; x.a=7; x.get();`
	p := parser.New(lexer.New(&input))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	c := compiler.New()
	if err, stopped := c.Compile(program); err != nil || stopped {
		t.Fatal(err, stopped)
	}
	data, err := c.Bytecode().GobEncode()
	if err != nil {
		t.Fatal(err)
	}
	var restored bytecode.Bytecode
	if err := restored.GobDecode(data); err != nil {
		t.Fatal(err)
	}
	m := NewDefault(&restored)
	if err := m.Run(); err != nil {
		t.Fatal(err)
	}
	if got := m.LastPoppedStackElem(); got == nil || got.Inspect() != "7" {
		t.Fatal(got)
	}
}

func TestMalformedThisLayout(t *testing.T) {
	cases := []struct {
		name      string
		receivers map[int]int
	}{
		{"negative field", map[int]int{-1: 0}},
		{"missing field", map[int]int{1: 0}},
		{"not a closure", map[int]int{0: 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			schema := types.TSharkStruct{Fields: []types.TSharkStructField{{Name: "a", TypeName: "i64", Identity: "i64", Optional: true}}}
			layout := object.NewStructLayout(schema, []int{0}, tc.receivers)
			ins := append(code.Make(code.OpConstant, 0), code.Make(code.OpStruct, 1, 1)...)
			m := NewDefault(&bytecode.Bytecode{Instructions: ins, Constants: []object.Object{&object.Int64{Value: 1}, layout}})
			if err := m.Run(); err == nil {
				t.Fatal("invalid receiver layout accepted")
			}
		})
	}
}

func TestNativeStructLayoutExecution(t *testing.T) {
	serializer.RegisterTypes()
	cases := []struct {
		name, input, want string
		runtimeError      bool
	}{
		{"empty", `type S struct<>; let x:S={}; typeof(x);`, "struct<>", false},
		{"named permutations", `type S struct<a:i64,b:i64>; let x:S={a:1,b:2}; let y:S={b:3,a:4}; x.a*1000+x.b*100+y.a*10+y.b;`, "1243", false},
		{"default and mutation", `type S struct<mut a:i64,b:i64?=7>; let x:S={1}; x.a=3; x.a+x.b;`, "10", false},
		{"nested types", `type A struct<mut a:i64>; type B struct<inner:A>; let x:B={inner:{1}}; x.inner.a=2; x.inner.a;`, "2", false},
		{"receiver binding", `type S struct<mut a:i64,get?=()=>{this.a;}>; let x:S={1}; let y:S={2}; x.a=9; x.get()*10+y.get();`, "92", false},
		{"receiver override", `type S struct<a:i64,get?=()=>{this.a;}>; let x:S={1}; let y:S={2,()=>{9;}}; x.get()*10+y.get();`, "19", false},
		{"different nested receiver slots", `let f=(offset:i64)=>{type S struct<a:i64,get?=()=>{offset+this.a;}>; let x:S={2}; x.get();}; f(5);`, "7", false},
		{"typeof", `type S struct<mut a:i64,b:i64?=7>; let x:S={1}; typeof(x);`, "struct<a:i64,b:i64?>", false},
		{"dynamic type guard", `type S struct<mut a,set?=()=>{this.a=true;}>; let x:S={1}; x.set();`, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tc.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatal(p.Errors())
			}
			c := compiler.New()
			if err, stopped := c.Compile(program); err != nil || stopped {
				t.Fatal(err, stopped)
			}
			original := c.Bytecode()
			data, err := original.GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			var restored bytecode.Bytecode
			if err := restored.GobDecode(data); err != nil {
				t.Fatal(err)
			}
			count := 0
			if len(original.Constants) != len(restored.Constants) {
				t.Fatal("constant count changed")
			}
			for i, constant := range original.Constants {
				if layout, ok := constant.(*object.StructLayout); ok {
					count++
					decoded, ok := restored.Constants[i].(*object.StructLayout)
					if !ok || !reflect.DeepEqual(layout, decoded) {
						t.Fatalf("layout %d changed: %#v", i, restored.Constants[i])
					}
				}
			}
			if count == 0 {
				t.Fatal("compiler emitted no native layout constants")
			}
			for _, bc := range []*bytecode.Bytecode{original, &restored} {
				m := NewDefault(bc)
				err := m.Run()
				if (err != nil) != tc.runtimeError {
					t.Fatalf("runtime error=%v wantError=%v", err, tc.runtimeError)
				}
				if tc.runtimeError {
					continue
				}
				if got := m.LastPoppedStackElem(); got == nil || got.Inspect() != tc.want {
					t.Fatalf("got %v want %q", got, tc.want)
				}
			}
		})
	}
}

func TestInvalidNativeStructLayouts(t *testing.T) {
	field := types.TSharkStructField{Name: "a", TypeName: "i64", Identity: "i64"}
	cases := []struct {
		name   string
		fields []types.TSharkStructField
		order  []int
		values int
		legacy bool
	}{
		{"old JSON", nil, nil, 0, true},
		{"field count", []types.TSharkStructField{field}, nil, 0, false},
		{"order count", []types.TSharkStructField{field}, nil, 1, false},
		{"negative order", []types.TSharkStructField{field}, []int{-1}, 1, false},
		{"out of bounds order", []types.TSharkStructField{field}, []int{1}, 1, false},
		{"duplicate field names", []types.TSharkStructField{field, field}, []int{0, 1}, 2, false},
		{"duplicate slots", []types.TSharkStructField{field, {Name: "b", TypeName: "i64", Identity: "i64"}}, []int{0, 0}, 2, false},
		{"empty name", []types.TSharkStructField{{TypeName: "i64", Identity: "i64"}}, []int{0}, 1, false},
		{"empty type", []types.TSharkStructField{{Name: "a", Identity: "i64"}}, []int{0}, 1, false},
		{"empty identity", []types.TSharkStructField{{Name: "a", TypeName: "i64"}}, []int{0}, 1, false},
		{"wrong value type", []types.TSharkStructField{{Name: "a", TypeName: "bool", Identity: "bool"}}, []int{0}, 1, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var layout object.Object = object.NewStructLayout(types.TSharkStruct{Fields: tc.fields}, tc.order, nil)
			if tc.legacy {
				layout = &object.String{Value: `{"Schema":{"Fields":[]},"Order":[]}`}
			}
			ins := code.Instructions{}
			for i := 0; i < tc.values; i++ {
				ins = append(ins, code.Make(code.OpConstant, 0)...)
			}
			ins = append(ins, code.Make(code.OpStruct, tc.values, 1)...)
			m := NewDefault(&bytecode.Bytecode{Instructions: ins, Constants: []object.Object{&object.Int64{Value: 1}, layout}})
			if err := m.Run(); err == nil {
				t.Fatal("invalid layout accepted")
			}
		})
	}
}

func parse(input string) *ast.Program {
	l := lexer.New(&input)
	p := parser.New(l)
	return p.ParseProgram()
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

func TestFunctionSignatureOptionality(t *testing.T) {
	tests := []struct {
		name, input string
		want        interface{}
	}{
		{"reported_mismatch", `let d: func<(i64)->i64> = (mut x: i64? = 1): i64 => { x + 10; };`, nil},
		{"reverse_mismatch", `let d: func<(i64?)->i64> = (x: i64): i64 => { x + 10; };`, nil},
		{"implicit_optional_marker", `let d: func<(i64)->i64> = (x: i64 = 1): i64 => { x + 10; };`, nil},
		{"inferred_default_type", `let d: func<(i64)->i64> = (x = 1): i64 => { x + 10; };`, nil},
		{"later_parameter_mismatch", `let d: func<(i64,i64)->i64> = (x: i64, y: i64? = 1): i64 => { x + y; };`, nil},
		{"different_optional_base_types", `let d: func<(i64?)->i64> = (x: bool? = true): i64 => { 1; };`, nil},
		{"different_return_type", `let d: func<(i64?)->bool> = (x: i64? = 1): i64 => { x + 10; };`, nil},
		{"different_arity", `let d: func<(i64,i64?)->i64> = (x: i64): i64 => { x; };`, nil},
		{"identifier_initializer", `let f = (x: i64? = 1): i64 => { x + 10; }; let d: func<(i64)->i64> = f;`, nil},
		{"reassignment", `let mut d: func<(i64)->i64> = (x: i64): i64 => { x; }; d = (x: i64? = 1): i64 => { x; };`, nil},
		{"callback_mismatch", `let apply = (f: func<(i64?)->i64>): i64 => { f(); }; apply((x: i64): i64 => { x; });`, nil},
		{"returned_function_mismatch", `let factory = (): func<(i64)->i64> => { (x: i64? = 1): i64 => { x + 10; }; };`, nil},
		{"required_any_is_not_optional", `let d: func<(any)->i64> = (x: i64? = 1): i64 => { x; };`, nil},
		{"matching_required", `let d: func<(i64)->i64> = (x: i64): i64 => { x + 10; }; d(2);`, 12},
		{"matching_optional_typeof", `let d: func<(i64?)->i64> = (mut x: i64? = 1): i64 => { x + 10; }; typeof(d);`, "func<(i64?)->i64>"},
		{"matching_optional_calls", `let d: func<(i64?)->i64> = (x: i64? = 1): i64 => { let n: i64 = x; n + 10; }; d(2) + d();`, 23},
		{"matching_inferred_default", `let d: func<(i64?)->i64> = (x = 1): i64 => { x + 10; }; d();`, 11},
		{"inferred_signature_typeof", `let d = (mut x: i64? = 1): i64 => { x + 10; }; typeof(d);`, "func<(i64?)->i64>"},
		{"matching_callback", `let apply = (f: func<(i64?)->i64>): i64 => { f(); }; apply((x: i64? = 1): i64 => { x + 10; });`, 11},
		{"matching_returned_function", `let factory = (): func<(i64?)->i64> => { (x: i64? = 1): i64 => { x + 10; }; }; factory()();`, 11},
		{"dynamic_annotation_preserves_typeof", `let d: func<(any?)->i64> = (x: i64? = 1): i64 => { x; }; typeof(d);`, "func<(i64?)->i64>"},
		{"ordinary_optional_value", `let n: i64? = 1; let x: i64 = n; x;`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tt.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("unexpected parser errors: %+v", p.Errors())
			}
			c := compiler.New()
			err, stopped := c.Compile(program)
			if stopped {
				t.Fatal("compilation stopped unexpectedly")
			}
			if tt.want == nil {
				if err == nil {
					t.Fatal("compiler accepted mismatched function signature")
				}
				if err.ErrCode != exception.SharkErrorTypeMismatch {
					t.Fatalf("expected type mismatch, got %+v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected compiler error: %+v", err)
			}
			machine := NewDefault(c.Bytecode())
			if err := machine.Run(); err != nil {
				t.Fatalf("unexpected runtime error: %+v", err)
			}
			testExpectedObject(t, tt.want, machine.LastPoppedStackElem())
		})
	}
}
