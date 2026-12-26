package object

import (
	"math"
	"shark/types"
	"testing"
)

func TestStringHashKey(t *testing.T) {
	t.Run("should return the same hash key for the same string", func(t *testing.T) {
		hello1 := &String{Value: "Hello World"}
		hello2 := &String{Value: "Hello World"}
		diff1 := &String{Value: "My name is johnny"}
		diff2 := &String{Value: "My name is johnny"}

		if hello1.HashKey() != hello2.HashKey() {
			t.Errorf("strings with same content have different hash keys")
		}

		if diff1.HashKey() != diff2.HashKey() {
			t.Errorf("strings with same content have different hash keys")
		}

		if hello1.HashKey() == diff1.HashKey() {
			t.Errorf("strings with different content have same hash keys")
		}
	})
}

func TestObjects(t *testing.T) {
	t.Run("should return the correct array object", func(t *testing.T) {
		arrayObj := &Array{Elements: []Object{&Int64{Value: 1}, &Int64{Value: 2}, &Int64{Value: 3}}} // [1, 2, 3]
		expectedType := types.TSharkArray{Collection: types.TSharkI64{}}
		if !arrayObj.Type().Is(expectedType) {
			t.Errorf("wrong type. expected=%s, got=%s", expectedType.SharkTypeString(), arrayObj.Type().SharkTypeString())
		}

		if len(arrayObj.Elements) != 3 {
			t.Errorf("wrong number of elements. expected=%d, got=%d", 3, len(arrayObj.Elements))
		}

		if arrayObj.Elements[0].(*Int64).Value != 1 {
			t.Errorf("wrong value for first element. expected=%d, got=%d", 1, arrayObj.Elements[0].(*Int64).Value)
		}

		if arrayObj.Elements[1].(*Int64).Value != 2 {
			t.Errorf("wrong value for second element. expected=%d, got=%d", 2, arrayObj.Elements[1].(*Int64).Value)
		}

		if arrayObj.Elements[2].(*Int64).Value != 3 {
			t.Errorf("wrong value for third element. expected=%d, got=%d", 3, arrayObj.Elements[2].(*Int64).Value)
		}

		if arrayObj.Inspect() != "[1, 2, 3]" {
			t.Errorf("wrong inspect. expected=%s, got=%s", "[1, 2, 3]", arrayObj.Inspect())
		}
	})

	t.Run("should return the correct boolean object", func(t *testing.T) {
		boolObj := &Boolean{Value: true}
		expectedType := types.TSharkBool{}
		if !(boolObj).Type().Is(expectedType) {
			t.Errorf("wrong type. expected=%s, got=%s", expectedType.SharkTypeString(), boolObj.Type().SharkTypeString())
		}

		if boolObj.Value != true {
			t.Errorf("wrong value. expected=%t, got=%t", true, boolObj.Value)
		}

		if boolObj.Inspect() != "true" {
			t.Errorf("wrong inspect. expected=%s, got=%s", "true", boolObj.Inspect())
		}
	})

	t.Run("should return the correct error object", func(t *testing.T) {
		errorObj := &Error{Message: "something went wrong"}
		expectedType := types.TSharkError{}
		if !errorObj.Type().Is(expectedType) {
			t.Errorf("wrong type. expected=%s, got=%s", expectedType.SharkTypeString(), errorObj.Type().SharkTypeString())
		}

		if errorObj.Message != "something went wrong" {
			t.Errorf("wrong message. expected=%s, got=%s", "something went wrong", errorObj.Message)
		}

		if errorObj.Inspect() != "ERROR: something went wrong" {
			t.Errorf("wrong inspect. expected=%s, got=%s", "ERROR: something went wrong", errorObj.Inspect())
		}
	})

	t.Run("should return the correct hash object", func(t *testing.T) {
		hashObj := &Hash{Pairs: map[HashKey]HashPair{
			(&String{Value: "one"}).HashKey(): {Key: &String{Value: "one"}, Value: &Int64{Value: 1}},
			(&String{Value: "two"}).HashKey(): {Key: &String{Value: "two"}, Value: &Int64{Value: 2}},
		}}
		expectedType := types.TSharkHashMap{Indexes: types.TSharkString{}, Collects: types.TSharkI64{}}
		if !hashObj.Type().Is(expectedType) {
			t.Errorf("wrong type. expected=%s, got=%s", expectedType.SharkTypeString(), hashObj.Type().SharkTypeString())
		}

		if len(hashObj.Pairs) != 2 {
			t.Errorf("wrong number of pairs. expected=%d, got=%d", 2, len(hashObj.Pairs))
		}

		if hashObj.Inspect() != `{one: 1, two: 2}` {
			t.Errorf("wrong inspect. expected=%s, got=%s", `{one: 1, two: 2}`, hashObj.Inspect())
		}
	})

	t.Run("should return the correct int object", func(t *testing.T) {
		intObj := &Int64{Value: 1}
		expectedType := types.TSharkI64{}
		if !intObj.Type().Is(expectedType) {
			t.Errorf("wrong type. expected=%s, got=%s", expectedType.SharkTypeString(), intObj.Type().SharkTypeString())
		}

		if intObj.Value != 1 {
			t.Errorf("wrong value. expected=%d, got=%d", 1, intObj.Value)
		}

		if intObj.Inspect() != "1" {
			t.Errorf("wrong inspect. expected=%s, got=%s", "1", intObj.Inspect())
		}
	})

	t.Run("should return the correct string object", func(t *testing.T) {
		strObj := &String{Value: "Hello World"}
		expectedType := types.TSharkString{}
		if !strObj.Type().Is(expectedType) {
			t.Errorf("wrong type. expected=%s, got=%s", expectedType.SharkTypeString(), strObj.Type().SharkTypeString())
		}

		if strObj.Value != "Hello World" {
			t.Errorf("wrong value. expected=%s, got=%s", "Hello World", strObj.Value)
		}

		if strObj.Inspect() != "Hello World" {
			t.Errorf("wrong inspect. expected=%s, got=%s", "Hello World", strObj.Inspect())
		}
	})
}

func TestRegressionBuiltinBadArguments(t *testing.T) {
	tests := []struct {
		name string
		fn   BuiltinFunction
		args []Object
	}{
		{"len no args", Len, nil}, {"len too many", Len, []Object{&String{Value: "x"}, &String{Value: "y"}}},
		{"len integer", Len, []Object{&Int64{Value: 1}}}, {"first no args", First, nil},
		{"first bool", First, []Object{&Boolean{Value: true}}}, {"last no args", Last, nil},
		{"last integer", Last, []Object{&Int64{Value: 1}}}, {"rest no args", Rest, nil},
		{"rest wrong type", Rest, []Object{&String{Value: "abc"}}}, {"push no args", Push, nil},
		{"push wrong type", Push, []Object{&Int64{Value: 1}, &Int64{Value: 2}}},
		{"typeof no args", ObjType, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("builtin panicked instead of returning Error: %v", r)
				}
			}()
			got := tt.fn(tt.args...)
			e, ok := got.(*Error)
			if !ok || e.Message == "" {
				t.Errorf("wanted nonempty error object, got %T (%+v)", got, got)
			}
		})
	}
}

func TestRegressionBuiltinStringCharacters(t *testing.T) {
	tests := []struct {
		name, input string
		fn          BuiltinFunction
		want        interface{}
	}{
		{"ascii first", "abc", First, "a"}, {"ascii last", "abc", Last, "c"},
		{"empty first", "", First, nil}, {"empty last", "", Last, nil},
		{"accent first", "éx", First, "é"}, {"accent last", "xé", Last, "é"},
		{"emoji first", "🐟a", First, "🐟"}, {"emoji last", "a🐟", Last, "🐟"},
		{"empty length", "", Len, int64(0)}, {"ascii length", "abc", Len, int64(3)},
		{"unicode length", "é🐟a", Len, int64(3)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.fn(&String{Value: tt.input})
			switch w := tt.want.(type) {
			case nil:
				if got != nil {
					t.Errorf("want nil, got %+v", got)
				}
			case string:
				s, ok := got.(*String)
				if !ok || s.Value != w {
					t.Errorf("want string %q, got %+v", w, got)
				}
			case int64:
				n, ok := got.(*Int64)
				if !ok || n.Value != w {
					t.Errorf("want integer %d, got %+v", w, got)
				}
			}
		})
	}
}

func TestRegressionBuiltinArrayCopy(t *testing.T) {
	tests := []struct {
		name        string
		fn          BuiltinFunction
		appendValue bool
		want        []int64
	}{
		{"rest", Rest, false, []int64{2, 3}}, {"push", Push, true, []int64{1, 2, 3, 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := &Array{Elements: []Object{&Int64{Value: 1}, &Int64{Value: 2}, &Int64{Value: 3}}}
			args := []Object{src}
			if tt.appendValue {
				args = append(args, &Int64{Value: 4})
			}
			got, ok := tt.fn(args...).(*Array)
			if !ok || len(got.Elements) != len(tt.want) {
				t.Fatalf("bad result: %+v", got)
			}
			for i, w := range tt.want {
				n, ok := got.Elements[i].(*Int64)
				if !ok || n.Value != w {
					t.Errorf("element %d got %+v want %d", i, got.Elements[i], w)
				}
			}
			got.Elements[0] = &Int64{Value: 99}
			for i, w := range []int64{1, 2, 3} {
				if src.Elements[i].(*Int64).Value != w {
					t.Errorf("original array changed at %d", i)
				}
			}
		})
	}
}

func TestRegressionObjectHashTypeSeparation(t *testing.T) {
	tests := []struct {
		name  string
		a, b  Hashable
		equal bool
	}{
		{"same unicode string", &String{Value: "árvíz"}, &String{Value: "árvíz"}, true},
		{"different unicode string", &String{Value: "é"}, &String{Value: "e"}, false},
		{"integer vs boolean", &Int64{Value: 1}, &Boolean{Value: true}, false},
		{"integer vs string", &Int64{Value: 1}, &String{Value: "1"}, false},
		{"zero vs false", &Int64{Value: 0}, &Boolean{Value: false}, false},
		{"negative vs positive", &Int64{Value: -1}, &Int64{Value: 1}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.HashKey() == tt.b.HashKey(); got != tt.equal {
				t.Errorf("hash key equality=%v want %v", got, tt.equal)
			}
		})
	}
}

func TestDoubleObject(t *testing.T) {
	tests := []struct {
		value float64
		text  string
	}{
		{34.5385, "34.5385"},
		{0, "0"},
		{math.Copysign(0, -1), "-0"},
		{-1.25, "-1.25"},
		{math.Inf(1), "+Inf"},
		{math.NaN(), "NaN"},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			d := &Double{Value: tt.value}
			if d.Inspect() != tt.text || d.Type().SharkTypeString() != "double" {
				t.Fatalf("wrong object: %s (%s)", d.Inspect(), d.Type().SharkTypeString())
			}
			encoded, err := d.GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			var decoded Double
			if err := decoded.GobDecode(encoded); err != nil {
				t.Fatal(err)
			}
			if math.Float64bits(decoded.Value) != math.Float64bits(tt.value) {
				t.Fatalf("round trip changed bits")
			}
		})
	}
	for _, n := range []int{0, 7, 9} {
		if err := (&Double{}).GobDecode(make([]byte, n)); err == nil {
			t.Errorf("accepted %d-byte payload", n)
		}
	}
}
