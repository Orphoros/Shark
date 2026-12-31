package serializer

import (
	"bytes"
	"encoding/gob"
	"math"
	"reflect"
	"shark/bytecode"
	"shark/code"
	"shark/object"
	"shark/types"
	"strings"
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

func TestStructLayoutSerialization(t *testing.T) {
	RegisterTypes()
	field := types.TSharkStructField{Name: "a", Mutable: true, Infer: true}
	field.SetType(types.TSharkI64{})
	method := types.TSharkStructField{Name: "greet", TypeName: "func<()->any>", Identity: "func<()->any>", Optional: true}
	nested := types.TSharkStructField{Name: "nested", TypeName: "struct<x:i64>", Identity: "struct<mut x:i64>"}
	cases := []struct {
		name      string
		fields    []types.TSharkStructField
		order     []int
		receivers map[int]int
		display   string
	}{
		{"empty", nil, nil, nil, "struct<> order=[]"},
		{"optional scalar", []types.TSharkStructField{{Name: "value", TypeName: "i64", Identity: "i64", Optional: true}}, []int{0}, nil, "struct<value:i64?> order=[0]"},
		{"typed field", []types.TSharkStructField{field}, []int{0}, nil, "struct<mut a:i64> order=[0]"},
		{"optional receiver", []types.TSharkStructField{field, method}, []int{1, 0}, map[int]int{1: 0}, "struct<mut a:i64,greet:func<()->any>?> order=[1 0] receivers=map[1:0]"},
		{"nested identity", []types.TSharkStructField{nested}, []int{0}, nil, "struct<nested:struct<mut x:i64>> order=[0]"},
		{"multiple receiver slots", []types.TSharkStructField{field, method, {Name: "f", TypeName: "func<()->any>", Identity: "func<()->any>", Optional: true}}, []int{0, 2, 1}, map[int]int{1: 2, 2: 0}, "struct<mut a:i64,greet:func<()->any>?,f:func<()->any>?> order=[0 2 1] receivers=map[1:2 2:0]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			schema := types.TSharkStruct{Alias: "compiler-only alias", Fields: append([]types.TSharkStructField(nil), tc.fields...)}
			order := append([]int(nil), tc.order...)
			receivers := map[int]int{}
			for field, slot := range tc.receivers {
				receivers[field] = slot
			}
			layout := object.NewStructLayout(schema, order, receivers)
			if layout.Schema.Alias != "" {
				t.Fatal("compiler alias leaked into runtime layout")
			}
			for _, f := range layout.Schema.Fields {
				if f.Type != nil || f.Infer {
					t.Fatal("compiler-only type leaked into runtime layout")
				}
			}
			if len(schema.Fields) > 0 {
				schema.Fields[0].Name = "changed"
				order[0] = -1
			}
			for field := range receivers {
				receivers[field] = -1
			}
			if layout.Inspect() != tc.display {
				t.Fatalf("layout changed or formatted incorrectly: %s", layout.Inspect())
			}
			bc := &bytecode.Bytecode{Instructions: code.Make(code.OpStruct, len(layout.Schema.Fields), 1), Constants: []object.Object{&object.String{Value: "ordinary string"}, layout, &object.Int64{Value: 42}}}
			check := func(decoded *bytecode.Bytecode) {
				t.Helper()
				if len(decoded.Constants) != 3 {
					t.Fatal("wrong constant count")
				}
				got, ok := decoded.Constants[1].(*object.StructLayout)
				if !ok || !reflect.DeepEqual(got, layout) {
					t.Fatalf("layout changed: %#v", decoded.Constants[1])
				}
				if !reflect.DeepEqual(bc.Instructions, decoded.Instructions) {
					t.Fatal("instructions changed")
				}
				if s, ok := decoded.Constants[0].(*object.String); !ok || s.Value != "ordinary string" {
					t.Fatal("string changed")
				}
				if n, ok := decoded.Constants[2].(*object.Int64); !ok || n.Value != 42 {
					t.Fatal("integer changed")
				}
				if !strings.HasSuffix(decoded.ToString(), "\n@constants:\n| 0000 string: \"ordinary string\"\n| 0001 struct: "+tc.display+"\n| 0002 i64: 42\n") {
					t.Fatal(decoded.ToString())
				}
			}
			encoded, err := bc.GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			var decoded bytecode.Bytecode
			if err := decoded.GobDecode(encoded); err != nil {
				t.Fatal(err)
			}
			check(&decoded)
			for _, kind := range []bytecode.Type{bytecode.BcTypeNormal, bytecode.BcTypeCompressedBrotli} {
				encoded, err := bc.ToObj(kind, bytecode.BcVersionOnos1)
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := bytecode.FromBytes(encoded)
				if err != nil {
					t.Fatal(err)
				}
				check(decoded)
			}
		})
	}
}

func TestCompactStructLayoutGob(t *testing.T) {
	RegisterTypes()
	fields := []types.TSharkStructField{
		{Name: "name", TypeName: "string", Identity: "string"},
		{Name: "age", TypeName: "i64", Identity: "i64"},
		{Name: "isAdult", TypeName: "func<()->any>", Identity: "func<()->any>", Optional: true},
		{Name: "greet", TypeName: "func<()->any>", Identity: "func<()->any>", Optional: true},
	}
	cases := []struct {
		name      string
		fields    []types.TSharkStructField
		order     []int
		receivers map[int]int
	}{
		{"empty", nil, nil, nil},
		{"person", fields, []int{0, 1, 2, 3}, map[int]int{2: 0, 3: 0}},
		{"reordered", fields, []int{3, 1, 0, 2}, map[int]int{2: 129, 3: 0}},
		{"flags and nested identity", []types.TSharkStructField{{Name: "nested", TypeName: "array<struct<x:i64?>>", Identity: "array<struct<mut x:i64?>>", Mutable: true, Optional: true}}, []int{0}, nil},
		{"compound", []types.TSharkStructField{{Name: "value", TypeName: "func<(hashmap<string,tuple<i64,double,bool>>,array<any>)->null>", Identity: "func<(hashmap<string,tuple<i64,double,bool>>,array<any>)->null>"}}, []int{0}, nil},
		{"custom and unicode", []types.TSharkStructField{{Name: "név", TypeName: "CustomType_α", Identity: "CustomType_α"}}, []int{0}, nil},
		{"different identity", []types.TSharkStructField{{Name: "v", TypeName: "string", Identity: "other"}}, []int{0}, nil},
		{"literal high bytes", []types.TSharkStructField{{Name: "v", TypeName: "\x80\xff", Identity: "\x80\xff"}}, []int{0}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			layout := object.NewStructLayout(types.TSharkStruct{Fields: tc.fields}, tc.order, tc.receivers)
			payload, err := layout.GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 20; i++ {
				again, err := layout.GobEncode()
				if err != nil || !bytes.Equal(again, payload) {
					t.Fatalf("nondeterministic payload: %v", err)
				}
			}
			var decoded object.StructLayout
			if err := decoded.GobDecode(payload); err != nil || !reflect.DeepEqual(layout, &decoded) {
				t.Fatalf("round trip: %#v %v", decoded, err)
			}
			// Test actual interface gob encoding, not just the custom payload.
			var buf bytes.Buffer
			var constant object.Object = layout
			if err := gob.NewEncoder(&buf).Encode(&constant); err != nil {
				t.Fatal(err)
			}
			wire := append([]byte(nil), buf.Bytes()...)
			for _, name := range []string{"StructLayout", "TSharkStruct", "Schema", "Fields", "TypeName", "Identity", "Mutable", "Optional", "Receivers", "Order", "[]int", "map[int]int"} {
				if bytes.Contains(wire, []byte(name)) {
					t.Fatalf("Go metadata leaked into gob: %q", name)
				}
			}
			var restored object.Object
			if err := gob.NewDecoder(&buf).Decode(&restored); err != nil || !reflect.DeepEqual(restored, layout) {
				t.Fatalf("gob round trip: %#v %v", restored, err)
			}
			if tc.name == "person" {
				for _, name := range []string{"name", "age", "isAdult", "greet"} {
					if !bytes.Contains(wire, []byte(name)) {
						t.Fatalf("field name missing: %s", name)
					}
				}
				for _, name := range []string{"string", "i64", "func<()->any>"} {
					if bytes.Contains(wire, []byte(name)) {
						t.Fatalf("textual built-in type leaked: %s", name)
					}
				}
				if len(payload) > 64 {
					t.Fatalf("person layout payload is unexpectedly large: %d bytes", len(payload))
				}
			}
			// Every proper prefix must fail and must not overwrite a populated object.
			for i := 0; i < len(payload); i++ {
				if err := decoded.GobDecode(payload[:i]); err == nil || !reflect.DeepEqual(layout, &decoded) {
					t.Fatalf("accepted truncated payload or modified receiver at %d", i)
				}
			}
		})
	}
}

func TestCompactStructLayoutMalformed(t *testing.T) {
	// Version 1, one field named x, flags 0, one type token (i64),
	// order [0], zero receivers. Also acts as a stable wire-format fixture.
	valid := []byte{1, 1, 1, 'x', 0, 1, 0x81, 0, 0}
	layout := object.NewStructLayout(types.TSharkStruct{Fields: []types.TSharkStructField{{Name: "x", TypeName: "i64", Identity: "i64"}}}, []int{0}, nil)
	payload, err := layout.GobEncode()
	if err != nil || !bytes.Equal(payload, valid) {
		t.Fatalf("wire format changed: %x %v", payload, err)
	}
	replace := func(index int, value byte) []byte { p := append([]byte(nil), valid...); p[index] = value; return p }
	cases := []struct {
		name string
		data []byte
	}{
		{"version", replace(0, 2)},
		{"huge count", []byte{1, 0xff, 0xff, 0xff, 0xff, 0x0f}},
		{"overflow varint", []byte{1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
		{"field length", replace(2, 127)},
		{"empty name", replace(2, 0)},
		{"unknown flags", replace(4, 0x80)},
		{"identity missing", replace(4, 4)},
		{"empty type", replace(5, 0)},
		{"type length", replace(5, 127)},
		{"unknown type token", replace(6, 0xfe)},
		{"unfinished escape", replace(6, 0xff)},
		{"bad order", replace(7, 1)},
		{"receiver count", replace(8, 2)},
		{"bad receiver field", []byte{1, 1, 1, 'x', 0, 1, 0x81, 0, 1, 1, 0}},
		{"duplicate receivers", []byte{1, 2, 1, 'x', 0, 1, 0x81, 1, 'y', 0, 1, 0x81, 0, 1, 2, 0, 0, 0, 1}},
		{"duplicate order", []byte{1, 2, 1, 'x', 0, 1, 0x81, 1, 'y', 0, 1, 0x81, 0, 0, 0}},
		{"trailing byte", append(append([]byte(nil), valid...), 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var decoded object.StructLayout
			if err := decoded.GobDecode(valid); err != nil {
				t.Fatal(err)
			}
			if err := decoded.GobDecode(tc.data); err == nil {
				t.Fatal("malformed payload accepted")
			}
			if !reflect.DeepEqual(layout, &decoded) {
				t.Fatal("failed decode changed receiver")
			}
		})
	}
	badEncode := []struct {
		name   string
		change func(*object.StructLayout)
	}{
		{"missing order", func(l *object.StructLayout) { l.Order = nil }},
		{"negative order", func(l *object.StructLayout) { l.Order[0] = -1 }},
		{"invalid order", func(l *object.StructLayout) { l.Order[0] = 1 }},
		{"invalid receiver field", func(l *object.StructLayout) { l.Receivers = map[int]int{1: 0} }},
		{"negative receiver slot", func(l *object.StructLayout) { l.Receivers = map[int]int{0: -1} }},
		{"missing field name", func(l *object.StructLayout) { l.Schema.Fields[0].Name = "" }},
		{"missing type name", func(l *object.StructLayout) { l.Schema.Fields[0].TypeName = "" }},
		{"missing identity", func(l *object.StructLayout) { l.Schema.Fields[0].Identity = "" }},
		{"compiler type", func(l *object.StructLayout) { l.Schema.Fields[0].Type = types.TSharkI64{} }},
		{"compiler inference", func(l *object.StructLayout) { l.Schema.Fields[0].Infer = true }},
		{"compiler alias", func(l *object.StructLayout) { l.Schema.Alias = "S" }},
	}
	for _, tc := range badEncode {
		t.Run(tc.name, func(t *testing.T) {
			var decoded object.StructLayout
			if err := decoded.GobDecode(valid); err != nil {
				t.Fatal(err)
			}
			tc.change(&decoded)
			if _, err := decoded.GobEncode(); err == nil {
				t.Fatal("invalid layout encoded")
			}
		})
	}
}
