package compiler

import (
	"shark/exception"
	"shark/lexer"
	"shark/parser"
	"shark/token"
	"shark/types"
	"testing"
)

func TestStaticTypeChecking(t *testing.T) {
	tests := []struct {
		name, input, result string
		invalid             bool
	}{
		{"integer arithmetic", "let x = 5 / 2;", "i64", false},
		{"mixed add", "let x = 1.5 + 2;", "double", false},
		{"mixed subtract", "let x = 2 - 1.5;", "double", false},
		{"mixed multiply", "let x = 1.5 * 2;", "double", false},
		{"mixed divide", "let x = 5 / 2.0;", "double", false},
		{"mixed power", "let x = 2.0 ** 3;", "double", false},
		{"mixed compare", "let x = 2.0 < 3;", "bool", false},
		{"mixed equal", "let x = 2 == 2.0;", "bool", false},
		{"string add", `let x = "a" + "b";`, "string", false},
		{"string equality", `let x = "a" != "b";`, "bool", false},
		{"logic", "let x = true && false;", "bool", false},
		{"truthiness", "let x = !1;", "bool", false},
		{"compound", "let mut x = 2.5; x += 2;", "double", false},
		{"dynamic operand", "let f = (a) => { a + 1; };", "", false},
		{"dynamic binding", `var x = 1; x = "a"; x + "b";`, "", false},
		{"typed parameter", "let f = (a: double): double => { a + 1; }; let x = f(2.0);", "double", false},
		{"typed return", "let f = (): double => { return 1.5 + 2; }; let x = f();", "double", false},
		{"default", "let f = (a = 1.5): double => { a + 1; }; let x = f();", "double", false},
		{"index", "let x = [1.5, 2.5][0];", "double", false},
		{"spread", `let x = ..."abc";`, "array<string>", false},
		{"range", "let x = 1..3;", "array<i64>", false},
		{"bad add", `1 + "x";`, "", true},
		{"bad sub", `"a" - "b";`, "", true},
		{"bad mul", "true * 2;", "", true},
		{"bad div", "1.5 / false;", "", true},
		{"bad power", `2 ** "x";`, "", true},
		{"bad less", `1 < "x";`, "", true},
		{"bad less equal", `"a" <= "b";`, "", true},
		{"bad greater", "1 > true;", "", true},
		{"bad greater equal", "true >= false;", "", true},
		{"bad equality", `1 == "1";`, "", true},
		{"bad inequality", "1 != false;", "", true},
		{"bad and left", "1 && true;", "", true},
		{"bad or right", "false || 1;", "", true},
		{"bad minus", `-"a";`, "", true},
		{"bad postfix", `let mut x = "a"; x++;`, "", true},
		{"bad prefix", `let mut x = "a"; --x;`, "", true},
		{"bad range", "1..2.0;", "", true},
		{"bad spread", "...1;", "", true},
		{"bad scalar index", "5[0];", "", true},
		{"bad index type", `[1]["x"];`, "", true},
		{"bad hash key", "{[1]: 2};", "", true},
		{"bad hash lookup", `{"x": 1}[[1]];`, "", true},
		{"bad indexed value", `let mut x = [1]; x[0] = "a";`, "", true},
		{"bad compound result", "let mut x = 2; x += 0.5;", "", true},
		{"bad initializer", "let x: i64 = 1 + 0.5;", "", true},
		{"bad argument", "let f = (a: i64) => { a; }; f(1.5 + 2);", "", true},
		{"bad return", "let f = (): i64 => { 1.5 + 2; };", "", true},
		{"bad explicit return", "let f = (): i64 => { return 1.5 + 2; };", "", true},
		{"bad missing return", "let f = (): i64 => { let x = 2; };", "", true},
		{"bad conditional return", `let f = (a: bool): i64 => { if (a) { 1; } else { "x"; }; };`, "", true},
		{"bad conditional operand", `1 + (if (true) { 1; } else { "x"; });`, "", true},
		{"bad conditional assignment", `let x: i64 = if (true) { 1; } else { "x"; };`, "", true},
		{"valid conditional return", `let f = (a: bool): i64 => { if (a) { 1; } else { 2; }; }; let x = f(true);`, "i64", false},
		{"typed default", "let f = (a: double = 1.5): double => { a + 1; }; let x = f();", "double", false},
		{"bad typed default", `let f = (a: i64 = "x") => { a; };`, "", true},
		{"rest array", "rest([1, 2]);", "", false},
		{"bad rest string", `rest("abc");`, "", true},
		{"bad call target", "let x = 2; x();", "", true},
		{"bad arity", "let f = (a: i64) => { a; }; f();", "", true},
		{"custom reassignment", "type myType i64; let mut x: myType = myType(5); let mut y: myType = myType(10); x = x + y;", "myType", false},
		{"custom nested arithmetic", "type myType i64; let x = (myType(5) + myType(10)) * myType(2);", "myType", false},
		{"custom typed initializer", "type myType i64; let x: myType = myType(5) + myType(10);", "myType", false},
		{"custom unary minus", "type myType i64; let x = -myType(5);", "myType", false},
		{"custom prefix", "type myType i64; let mut y = myType(5); let x = ++y;", "myType", false},
		{"custom postfix", "type myType i64; let mut y = myType(5); let x = y--;", "myType", false},
		{"custom double", "type Price double; let x = Price(1.25) + Price(2.5);", "Price", false},
		{"custom string", "type Label string; let x = Label(\"a\") + Label(\"b\");", "Label", false},
		{"custom function", "type myType i64; let f = (a: myType, b: myType): myType => { a + b; }; let x = f(myType(5), myType(10));", "myType", false},
		{"custom explicit return", "type myType i64; let f = (): myType => { return myType(5) + myType(10); }; let x = f();", "myType", false},
		{"custom assignment from primitive", "type myType i64; let mut x = myType(5); x = 10;", "", true},
		{"primitive assignment from custom", "type myType i64; let mut x = 5; x = myType(10);", "", true},
		{"custom invalid base operation", "type Label string; Label(\"a\") - Label(\"b\");", "", true},
		{"custom wrong result annotation", "type myType i64; let x: i64 = myType(5) + myType(10);", "", true},
		{"custom unknown operand", "type myType i64; let f = (a) => { myType(5) + a; };", "", true},
		{"custom same +", "type myType i64; let x = myType(10) + myType(2);", "myType", false},
		{"custom primitive right +", "type myType i64; myType(10) + 2;", "", true},
		{"custom primitive left +", "type myType i64; 10 + myType(2);", "", true},
		{"custom distinct +", "type myType i64; type otherType i64; myType(10) + otherType(2);", "", true},
		{"custom same -", "type myType i64; let x = myType(10) - myType(2);", "myType", false},
		{"custom primitive right -", "type myType i64; myType(10) - 2;", "", true},
		{"custom primitive left -", "type myType i64; 10 - myType(2);", "", true},
		{"custom distinct -", "type myType i64; type otherType i64; myType(10) - otherType(2);", "", true},
		{"custom same *", "type myType i64; let x = myType(10) * myType(2);", "myType", false},
		{"custom primitive right *", "type myType i64; myType(10) * 2;", "", true},
		{"custom primitive left *", "type myType i64; 10 * myType(2);", "", true},
		{"custom distinct *", "type myType i64; type otherType i64; myType(10) * otherType(2);", "", true},
		{"custom same /", "type myType i64; let x = myType(10) / myType(2);", "myType", false},
		{"custom primitive right /", "type myType i64; myType(10) / 2;", "", true},
		{"custom primitive left /", "type myType i64; 10 / myType(2);", "", true},
		{"custom distinct /", "type myType i64; type otherType i64; myType(10) / otherType(2);", "", true},
		{"custom same **", "type myType i64; let x = myType(10) ** myType(2);", "myType", false},
		{"custom primitive right **", "type myType i64; myType(10) ** 2;", "", true},
		{"custom primitive left **", "type myType i64; 10 ** myType(2);", "", true},
		{"custom distinct **", "type myType i64; type otherType i64; myType(10) ** otherType(2);", "", true},
		{"custom same ==", "type myType i64; let x = myType(10) == myType(2);", "bool", false},
		{"custom primitive right ==", "type myType i64; myType(10) == 2;", "", true},
		{"custom primitive left ==", "type myType i64; 10 == myType(2);", "", true},
		{"custom distinct ==", "type myType i64; type otherType i64; myType(10) == otherType(2);", "", true},
		{"custom same !=", "type myType i64; let x = myType(10) != myType(2);", "bool", false},
		{"custom primitive right !=", "type myType i64; myType(10) != 2;", "", true},
		{"custom primitive left !=", "type myType i64; 10 != myType(2);", "", true},
		{"custom distinct !=", "type myType i64; type otherType i64; myType(10) != otherType(2);", "", true},
		{"custom same <", "type myType i64; let x = myType(10) < myType(2);", "bool", false},
		{"custom primitive right <", "type myType i64; myType(10) < 2;", "", true},
		{"custom primitive left <", "type myType i64; 10 < myType(2);", "", true},
		{"custom distinct <", "type myType i64; type otherType i64; myType(10) < otherType(2);", "", true},
		{"custom same <=", "type myType i64; let x = myType(10) <= myType(2);", "bool", false},
		{"custom primitive right <=", "type myType i64; myType(10) <= 2;", "", true},
		{"custom primitive left <=", "type myType i64; 10 <= myType(2);", "", true},
		{"custom distinct <=", "type myType i64; type otherType i64; myType(10) <= otherType(2);", "", true},
		{"custom same >", "type myType i64; let x = myType(10) > myType(2);", "bool", false},
		{"custom primitive right >", "type myType i64; myType(10) > 2;", "", true},
		{"custom primitive left >", "type myType i64; 10 > myType(2);", "", true},
		{"custom distinct >", "type myType i64; type otherType i64; myType(10) > otherType(2);", "", true},
		{"custom same >=", "type myType i64; let x = myType(10) >= myType(2);", "bool", false},
		{"custom primitive right >=", "type myType i64; myType(10) >= 2;", "", true},
		{"custom primitive left >=", "type myType i64; 10 >= myType(2);", "", true},
		{"custom distinct >=", "type myType i64; type otherType i64; myType(10) >= otherType(2);", "", true},
		{"custom same ..", "type myType i64; let x = myType(10) .. myType(2);", "array<i64>", false},
		{"custom primitive right ..", "type myType i64; myType(10) .. 2;", "", true},
		{"custom primitive left ..", "type myType i64; 10 .. myType(2);", "", true},
		{"custom distinct ..", "type myType i64; type otherType i64; myType(10) .. otherType(2);", "", true},
		{"custom compound +=", "type myType i64; let mut x = myType(10); x += myType(2);", "myType", false},
		{"custom compound primitive +=", "type myType i64; let mut x = myType(10); x += 2;", "", true},
		{"primitive compound custom +=", "type myType i64; let mut x = 10; x += myType(2);", "", true},
		{"custom compound -=", "type myType i64; let mut x = myType(10); x -= myType(2);", "myType", false},
		{"custom compound primitive -=", "type myType i64; let mut x = myType(10); x -= 2;", "", true},
		{"primitive compound custom -=", "type myType i64; let mut x = 10; x -= myType(2);", "", true},
		{"custom compound *=", "type myType i64; let mut x = myType(10); x *= myType(2);", "myType", false},
		{"custom compound primitive *=", "type myType i64; let mut x = myType(10); x *= 2;", "", true},
		{"primitive compound custom *=", "type myType i64; let mut x = 10; x *= myType(2);", "", true},
		{"custom compound /=", "type myType i64; let mut x = myType(10); x /= myType(2);", "myType", false},
		{"custom compound primitive /=", "type myType i64; let mut x = myType(10); x /= 2;", "", true},
		{"primitive compound custom /=", "type myType i64; let mut x = 10; x /= myType(2);", "", true},
		{"custom logic &&", "type Flag bool; let x = Flag(true) && Flag(false);", "bool", false},
		{"custom logic primitive right &&", "type Flag bool; Flag(true) && false;", "", true},
		{"custom logic primitive left &&", "type Flag bool; true && Flag(false);", "", true},
		{"custom logic distinct &&", "type Flag bool; type OtherFlag bool; Flag(true) && OtherFlag(false);", "", true},
		{"custom logic ||", "type Flag bool; let x = Flag(true) || Flag(false);", "bool", false},
		{"custom logic primitive right ||", "type Flag bool; Flag(true) || false;", "", true},
		{"custom logic primitive left ||", "type Flag bool; true || Flag(false);", "", true},
		{"custom logic distinct ||", "type Flag bool; type OtherFlag bool; Flag(true) || OtherFlag(false);", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := parser.New(lexer.New(&tt.input))
			program := p.ParseProgram()
			if len(p.Errors()) != 0 {
				t.Fatalf("parser diagnostics: %+v", p.Errors())
			}
			c := New()
			err, stopped := c.Compile(program)
			if stopped {
				t.Fatal("compilation stopped")
			}
			if tt.invalid {
				if err == nil || err.ErrType != exception.SharkErrorTypeCompiler || len(err.ErrCause) == 0 {
					t.Fatalf("expected located compiler error, got %+v", err)
				}
				wantCode := exception.SharkErrorTypeMismatch
				switch tt.name {
				case "bad arity":
					wantCode = exception.SharkErrorArgumentCount
				case "bad call target":
					wantCode = exception.SharkErrorNotCallable
				}
				if err.ErrCode != wantCode {
					t.Fatalf("expected error code %v, got %v (%+v)", wantCode, err.ErrCode, err)
				}
				if err.ErrCause[0].Pos.Line < 1 || err.ErrCause[0].Pos.ColFrom < 1 {
					t.Fatalf("invalid source position: %+v", err.ErrCause)
				}
				return
			}
			if err != nil {
				t.Fatalf("compile: %+v", err)
			}
			if tt.result != "" {
				sym, ok := c.GetSymbolTable().FindIdent("x")
				if !ok || sym.ObjType.SharkTypeString() != tt.result {
					t.Fatalf("expected x: %s, got %+v", tt.result, sym)
				}
			}
		})
	}
}

func TestBinaryTypeRules(t *testing.T) {
	operands := []struct {
		name string
		typ  types.ISharkType
	}{
		{"i64", types.TSharkI64{}}, {"double", types.TSharkDouble{}},
		{"bool", types.TSharkBool{}}, {"string", types.TSharkString{}},
		{"null", types.TSharkNull{}}, {"array", types.TSharkArray{Collection: types.TSharkI64{}}},
	}
	operators := []struct{ op, family string }{
		{"+", "add"}, {"-", "numeric"}, {"*", "numeric"}, {"/", "numeric"}, {"**", "numeric"},
		{"<", "order"}, {"<=", "order"}, {">", "order"}, {">=", "order"},
		{"==", "equal"}, {"!=", "equal"}, {"&&", "logic"}, {"||", "logic"}, {"..", "range"},
	}
	c := &Compiler{}
	for _, operator := range operators {
		for _, left := range operands {
			for _, right := range operands {
				t.Run(left.name+operator.op+right.name, func(t *testing.T) {
					numeric := (left.name == "i64" || left.name == "double") && (right.name == "i64" || right.name == "double")
					bothString := left.name == "string" && right.name == "string"
					bothBool := left.name == "bool" && right.name == "bool"
					want := ""
					switch operator.family {
					case "add", "numeric":
						if numeric {
							want = "i64"
							if left.name == "double" || right.name == "double" {
								want = "double"
							}
						}
						if operator.family == "add" && bothString {
							want = "string"
						}
					case "order":
						if numeric {
							want = "bool"
						}
					case "equal":
						if numeric || bothString || bothBool {
							want = "bool"
						}
					case "logic":
						if bothBool {
							want = "bool"
						}
					case "range":
						if left.name == "i64" && right.name == "i64" {
							want = "array<i64>"
						}
					}
					got, err := c.binaryResult(operator.op, left.typ, right.typ, token.Position{Line: 1, LineTo: 1, ColFrom: 1, ColTo: 2})
					if want == "" {
						if err == nil {
							t.Fatalf("expected error, got %v", got)
						}
						return
					}
					if err != nil || got == nil || got.SharkTypeString() != want {
						t.Fatalf("want %s, got %v (%v)", want, got, err)
					}
				})
			}
		}
	}
}

func TestUnknownOperandRules(t *testing.T) {
	tests := []struct {
		op          string
		left, right types.ISharkType
		want        string
	}{
		{"+", types.TSharkAny{}, types.TSharkI64{}, "any"},
		{"+", types.TSharkDouble{}, types.TSharkAny{}, "double"},
		{"+", types.TSharkString{}, types.TSharkAny{}, "string"},
		{"+", types.TSharkBool{}, types.TSharkAny{}, ""},
		{"-", types.TSharkAny{}, types.TSharkString{}, ""},
		{"<", types.TSharkAny{}, types.TSharkI64{}, "bool"},
		{"..", types.TSharkAny{}, types.TSharkI64{}, "array<i64>"},
		{"..", types.TSharkDouble{}, types.TSharkAny{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.left.SharkTypeString()+tt.op+tt.right.SharkTypeString(), func(t *testing.T) {
			got, err := (&Compiler{}).binaryResult(tt.op, tt.left, tt.right, token.Position{Line: 1, ColFrom: 1, ColTo: 2})
			if tt.want == "" {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil || got == nil || got.SharkTypeString() != tt.want {
				t.Fatalf("want %s got %v (%v)", tt.want, got, err)
			}
		})
	}
}
