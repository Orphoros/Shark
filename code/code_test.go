package code

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestMake(t *testing.T) {
	t.Run("should get the correct bytecode instruction", func(t *testing.T) {
		tests := []struct {
			op       Opcode
			operands []int
			expected []byte
		}{
			{OpConstant, []int{65534}, []byte{byte(OpConstant), 255, 254}},
			{OpAdd, []int{}, []byte{byte(OpAdd)}},
			{OpPower, []int{}, []byte{byte(OpPower)}},
			{OpAnd, []int{}, []byte{byte(OpAnd)}},
			{OpOr, []int{}, []byte{byte(OpOr)}},
			{OpPop, []int{}, []byte{byte(OpPop)}},
			{OpSub, []int{}, []byte{byte(OpSub)}},
			{OpMul, []int{}, []byte{byte(OpMul)}},
			{OpDiv, []int{}, []byte{byte(OpDiv)}},
			{OpTrue, []int{}, []byte{byte(OpTrue)}},
			{OpFalse, []int{}, []byte{byte(OpFalse)}},
			{OpEqual, []int{}, []byte{byte(OpEqual)}},
			{OpNotEqual, []int{}, []byte{byte(OpNotEqual)}},
			{OpGreaterThan, []int{}, []byte{byte(OpGreaterThan)}},
			{OpGreaterThanEqual, []int{}, []byte{byte(OpGreaterThanEqual)}},
			{OpMinus, []int{}, []byte{byte(OpMinus)}},
			{OpBang, []int{}, []byte{byte(OpBang)}},
			{OpJumpNotTruthy, []int{65534}, []byte{byte(OpJumpNotTruthy), 255, 254}},
			{OpJump, []int{65534}, []byte{byte(OpJump), 255, 254}},
			{OpNull, []int{}, []byte{byte(OpNull)}},
			{OpGetGlobal, []int{65534}, []byte{byte(OpGetGlobal), 255, 254}},
			{OpSetGlobal, []int{65534}, []byte{byte(OpSetGlobal), 255, 254}},
			{OpArray, []int{65534}, []byte{byte(OpArray), 255, 254}},
			{OpTuple, []int{65534}, []byte{byte(OpTuple), 255, 254}},
			{OpTupleDeconstruct, []int{65534}, []byte{byte(OpTupleDeconstruct), 255, 254}},
			{OpHash, []int{65534}, []byte{byte(OpHash), 255, 254}},
			{OpIndex, []int{}, []byte{byte(OpIndex)}},
			{OpCall, []int{255}, []byte{byte(OpCall), 255}},
			{OpReturnValue, []int{}, []byte{byte(OpReturnValue)}},
			{OpReturn, []int{}, []byte{byte(OpReturn)}},
			{OpGetLocal, []int{255}, []byte{byte(OpGetLocal), 255}},
			{OpSetLocal, []int{255}, []byte{byte(OpSetLocal), 255}},
			{OpGetBuiltin, []int{255}, []byte{byte(OpGetBuiltin), 255}},
			{OpClosure, []int{65534, 255}, []byte{byte(OpClosure), 255, 254, 255}},
			{OpIncrementLocal, []int{255}, []byte{byte(OpIncrementLocal), 255}},
			{OpIncrementGlobal, []int{65534}, []byte{byte(OpIncrementGlobal), 255, 254}},
			{OpDecrementGlobal, []int{65534}, []byte{byte(OpDecrementGlobal), 255, 254}},
			{OpDecrementLocal, []int{255}, []byte{byte(OpDecrementLocal), 255}},
			{OpSetLocalDefault, []int{255}, []byte{byte(OpSetLocalDefault), 255}},
			{OpRange, []int{}, []byte{byte(OpRange)}},
			{OpSpread, []int{}, []byte{byte(OpSpread)}},
		}

		for _, tt := range tests {
			instruction := Make(tt.op, tt.operands...)
			if len(instruction) != len(tt.expected) {
				t.Errorf("instruction has wrong length. want=%d, got=%d", len(tt.expected), len(instruction))
			}

			for i, b := range tt.expected {
				if instruction[i] != tt.expected[i] {
					t.Errorf("wrong byte at position %d. want=%d, got=%d", i, b, instruction[i])
				}
			}
		}

	})
}

func TestInstructionString(t *testing.T) {
	t.Run("should get the correct string representation of the instruction", func(t *testing.T) {
		instructions := []Instructions{
			Make(OpAdd),
			Make(OpConstant, 2),
			Make(OpConstant, 65535),
			Make(OpSub),
			Make(OpMul),
			Make(OpDiv),
			Make(OpTrue),
			Make(OpFalse),
			Make(OpEqual),
			Make(OpNotEqual),
			Make(OpGreaterThan),
			Make(OpMinus),
			Make(OpBang),
			Make(OpJumpNotTruthy, 65534),
			Make(OpJump, 65534),
			Make(OpNull),
			Make(OpGetGlobal, 65534),
			Make(OpSetGlobal, 65534),
			Make(OpArray, 65534),
			Make(OpHash, 65534),
			Make(OpIndex),
			Make(OpCall, 255),
			Make(OpReturnValue),
			Make(OpReturn),
			Make(OpGetLocal, 1),
			Make(OpSetLocal, 2),
			Make(OpGetBuiltin, 255),
			Make(OpClosure, 65534, 255),
			Make(OpAnd),
			Make(OpOr),
			Make(OpPower),
			Make(OpGreaterThanEqual),
			Make(OpIncrementGlobal, 65534),
			Make(OpIncrementLocal, 255),
			Make(OpDecrementGlobal, 65534),
			Make(OpDecrementLocal, 255),
			Make(OpSetLocalDefault, 255),
			Make(OpRange),
			Make(OpSpread),
			Make(OpTuple, 65534),
			Make(OpTupleDeconstruct, 65534),
		}

		expected := `0000 OpAdd
0001 OpConstant 2
0004 OpConstant 65535
0007 OpSub
0008 OpMul
0009 OpDiv
0010 OpTrue
0011 OpFalse
0012 OpEqual
0013 OpNotEqual
0014 OpGreaterThan
0015 OpMinus
0016 OpBang
0017 OpJumpNotTruthy 65534
0020 OpJump 65534
0023 OpNull
0024 OpGetGlobal 65534
0027 OpSetGlobal 65534
0030 OpArray 65534
0033 OpHash 65534
0036 OpIndex
0037 OpCall 255
0039 OpReturnValue
0040 OpReturn
0041 OpGetLocal 1
0043 OpSetLocal 2
0045 OpGetBuiltin 255
0047 OpClosure 65534 255
0051 OpAnd
0052 OpOr
0053 OpPower
0054 OpGreaterThanEqual
0055 OpIncrementGlobal 65534
0058 OpIncrementLocal 255
0060 OpDecrementGlobal 65534
0063 OpDecrementLocal 255
0065 OpSetLocalDefault 255
0067 OpRange
0068 OpSpread
0069 OpTuple 65534
0072 OpTupleDeconstruct 65534
`

		concatted := Instructions{}

		for _, ins := range instructions {
			concatted = append(concatted, ins...)
		}

		if concatted.String() != expected {
			t.Errorf("instructions wrongly formatted.\nwant=%q\ngot=%q", expected, concatted.String())
		}
	})
}

func TestReadOperands(t *testing.T) {
	t.Run("should read the correct operands", func(t *testing.T) {
		tests := []struct {
			op        Opcode
			operands  []int
			bytesRead int
		}{
			{OpConstant, []int{65534}, 2},
			{OpGetLocal, []int{255}, 1},
			{OpSetLocal, []int{255}, 1},
			{OpGetBuiltin, []int{255}, 1},
			{OpCall, []int{255}, 1},
			{OpJumpNotTruthy, []int{65534}, 2},
			{OpJump, []int{65534}, 2},
			{OpGetGlobal, []int{65534}, 2},
			{OpSetGlobal, []int{65534}, 2},
			{OpArray, []int{65534}, 2},
			{OpHash, []int{65534}, 2},
			{OpClosure, []int{65534, 255}, 3},
			{OpIncrementGlobal, []int{65534}, 2},
			{OpIncrementLocal, []int{255}, 1},
			{OpDecrementGlobal, []int{65534}, 2},
			{OpDecrementLocal, []int{255}, 1},
			{OpSetLocalDefault, []int{255}, 1},
		}

		for _, tt := range tests {
			instruction := Make(tt.op, tt.operands...)

			def, err := Lookup(byte(tt.op))
			if err != nil {
				t.Fatalf("definition not found: %q", err)
			}

			operandsRead, n := ReadOperands(def, instruction[1:])
			if n != tt.bytesRead {
				t.Fatalf("wrong number of bytes read. want=%d, got=%d", tt.bytesRead, n)
			}

			for i, want := range tt.operands {
				if operandsRead[i] != want {
					t.Errorf("wrong operand at position %d. want=%d, got=%d", i, want, operandsRead[i])
				}
			}
		}
	})
}

func TestRegressionCodeOperandBoundaries(t *testing.T) {
	tests := []struct {
		name string
		op   Opcode
		args []int
		want []byte
	}{
		{"zero width", OpRange, nil, []byte{byte(OpRange)}},
		{"one byte zero", OpCall, []int{0}, []byte{byte(OpCall), 0}},
		{"one byte max", OpCall, []int{255}, []byte{byte(OpCall), 255}},
		{"two bytes 256", OpConstant, []int{256}, []byte{byte(OpConstant), 1, 0}},
		{"two bytes max", OpConstant, []int{65535}, []byte{byte(OpConstant), 255, 255}},
		{"mixed widths max", OpClosure, []int{65535, 255}, []byte{byte(OpClosure), 255, 255, 255}},
		{"tuple deconstruct", OpTupleDeconstruct, []int{257}, []byte{byte(OpTupleDeconstruct), 1, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Make(tt.op, tt.args...)
			if !bytes.Equal(got, tt.want) {
				t.Fatalf("encoded %v want %v", got, tt.want)
			}
			def, err := Lookup(byte(tt.op))
			if err != nil {
				t.Fatal(err)
			}
			decoded, n := ReadOperands(def, got[1:])
			if n != len(got)-1 || len(decoded) != len(tt.args) {
				t.Fatalf("bad operand count/width: %v %d", decoded, n)
			}
			for i, w := range tt.args {
				if decoded[i] != w {
					t.Errorf("operand %d=%d want %d", i, decoded[i], w)
				}
			}
		})
	}
}

func TestRegressionCodeDisassembly(t *testing.T) {
	tests := []struct {
		name string
		ins  Instructions
		want string
	}{
		{"empty", nil, ""},
		{"mixed widths", Instructions{byte(OpClosure), 1, 2, 3, byte(OpCall), 255, byte(OpPop)}, "0000 OpClosure 258 3\n0004 OpCall 255\n0006 OpPop\n"},
		{"tuple offsets", Instructions{byte(OpTuple), 0, 2, byte(OpTupleDeconstruct), 0, 2, byte(OpPop)}, "0000 OpTuple 2\n0003 OpTupleDeconstruct 2\n0006 OpPop\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ins.String(); got != tt.want {
				t.Errorf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestRegressionCodeMalformedDisassembly(t *testing.T) {
	tests := []struct {
		name string
		ins  Instructions
	}{
		{"unknown", Instructions{255}}, {"truncated", Instructions{byte(OpConstant), 0}}, {"missing mixed operand", Instructions{byte(OpClosure), 0, 1}},
	}
	if name := os.Getenv("SHARK_REGRESSION_DISASSEMBLY_CHILD"); name != "" {
		for _, tt := range tests {
			if tt.name == name {
				out := tt.ins.String()
				if !strings.Contains(strings.ToLower(out), "error") {
					t.Errorf("expected disassembly error, got %q", out)
				}
				return
			}
		}
		t.Fatal("unknown child case")
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRegressionCodeMalformedDisassembly$")
			cmd.Env = append(os.Environ(), "SHARK_REGRESSION_DISASSEMBLY_CHILD="+tt.name, "GOMEMLIMIT=32MiB")
			out, err := cmd.CombinedOutput()
			if ctx.Err() != nil {
				t.Fatal("disassembler did not terminate for malformed bytecode")
			}
			if err != nil {
				t.Fatalf("child failed: %v\n%s", err, out)
			}
		})
	}
}
