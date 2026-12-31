package types

import (
	"shark/token"
	"strings"
)

type TSharkStructField struct {
	Name           string
	Type           ISharkType
	TypeName       string
	Identity       string
	Mutable        bool
	Optional       bool
	Infer          bool
	sourcePosition *token.Position
}

func (f *TSharkStructField) SetSourcePosition(pos token.Position) {
	f.sourcePosition = &pos
}

func (f TSharkStructField) SourcePosition() *token.Position {
	return f.sourcePosition
}

func (f *TSharkStructField) SetType(t ISharkType) {
	if t == nil {
		t = TSharkAny{}
	}
	f.Type = t
	f.TypeName = t.SharkTypeString()
	f.Identity = SharkDisplayType(t)
}

type TSharkStruct struct {
	// Alias is only for finding declaration defaults; it is not part of identity.
	Alias  string
	Fields []TSharkStructField
}

func (s TSharkStruct) FieldIndex(name string) int {
	for i, f := range s.Fields {
		if f.Name == name {
			return i
		}
	}
	return -1
}
func (s TSharkStruct) SharkTypeString() string { return s.format(false) }
func (s TSharkStruct) format(showMut bool) string {
	fields := make([]string, len(s.Fields))
	for i, f := range s.Fields {
		typ := f.TypeName
		if showMut && f.Identity != "" {
			typ = f.Identity
		}
		if typ == "" {
			typ = "any"
		}
		fields[i] = f.Name + ":" + typ
		if f.Optional {
			fields[i] += "?"
		}
		if showMut && f.Mutable {
			fields[i] = "mut " + fields[i]
		}
	}
	return "struct<" + strings.Join(fields, ",") + ">"
}
func (s TSharkStruct) Is(other ISharkType) bool {
	got, ok := other.(TSharkStruct)
	if !ok || len(s.Fields) != len(got.Fields) {
		return false
	}
	for i, want := range s.Fields {
		actual := got.Fields[i]
		if want.Name != actual.Name || want.Mutable != actual.Mutable || want.Optional != actual.Optional {
			return false
		}
		if want.Infer {
			continue
		}
		if nested, ok := want.Type.(TSharkStruct); ok {
			if actualNested, ok := actual.Type.(TSharkStruct); ok {
				if !nested.Is(actualNested) {
					return false
				}
				continue
			}
		}
		if want.Identity != actual.Identity {
			return false
		}
	}
	return true
}

// Hover uses this spelling; typeof continues to use SharkTypeString.
func SharkDisplayType(t ISharkType) string {
	if t == nil {
		return "any"
	}
	switch s := t.(type) {
	case TSharkStruct:
		return s.format(true)
	case TSharkArray:
		if s.Collection != nil {
			return "array<" + SharkDisplayType(s.Collection) + ">"
		}
	case TSharkHashMap:
		if s.Indexes != nil && s.Collects != nil {
			return "hashmap<" + SharkDisplayType(s.Indexes) + "," + SharkDisplayType(s.Collects) + ">"
		}
	case TSharkOptional:
		if s.Type != nil {
			return SharkDisplayType(s.Type) + "?"
		}
	case TSharkTuple:
		parts := make([]string, len(s.Collection))
		for i, v := range s.Collection {
			parts[i] = SharkDisplayType(v)
		}
		return "tuple<" + strings.Join(parts, ",") + ">"
	case TSharkFuncType:
		parts := make([]string, len(s.ArgsList))
		for i, v := range s.ArgsList {
			parts[i] = SharkDisplayType(v)
		}
		result := "func<(" + strings.Join(parts, ",") + ")"
		if s.ReturnT != nil {
			result += "->" + SharkDisplayType(s.ReturnT)
		}
		return result + ">"
	}
	return t.SharkTypeString()
}
