package serializer

import (
	"math"
	"shark/bytecode"
	"shark/code"
	"shark/object"
	"testing"
)

func TestDoubleBytecodeRoundTrip(t *testing.T) {
	RegisterTypes()
	tests := []struct {
		name  string
		value float64
	}{
		{"decimal", 34.5385},
		{"negative", -1.25},
		{"negative zero", math.Copysign(0, -1)},
		{"smallest subnormal", math.SmallestNonzeroFloat64},
		{"maximum finite", math.MaxFloat64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bc := &bytecode.Bytecode{Instructions: code.Make(code.OpConstant, 0), Constants: []object.Object{&object.Double{Value: tt.value}}}
			encoded, err := bc.GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			var decoded bytecode.Bytecode
			if err := decoded.GobDecode(encoded); err != nil {
				t.Fatal(err)
			}
			if len(decoded.Constants) != 1 {
				t.Fatalf("wrong constant count: %d", len(decoded.Constants))
			}
			d, ok := decoded.Constants[0].(*object.Double)
			if !ok || math.Float64bits(d.Value) != math.Float64bits(tt.value) {
				t.Fatalf("round trip changed value: %+v", decoded.Constants[0])
			}
		})
	}
}
