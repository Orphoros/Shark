package object

import (
	"encoding/binary"
	"fmt"
	"shark/types"
	"strings"
)

// Keep the runtime metadata behind an unexported embedded field: gob's type
// descriptor traversal ignores it, even when it calls our custom GobEncode.
type structLayoutData struct {
	Schema    types.TSharkStruct
	Order     []int
	Receivers map[int]int // field index -> closure free index
}

// StructLayout is an internal, gob-serializable constant.
// Order maps the initializer evaluation order to field declaration order.
type StructLayout struct {
	structLayoutData
}

// NewStructLayout snapshots the runtime metadata without retaining compiler types, inference state, alias names, or mutable compiler-owned slices/maps.
// This also keeps gob from traversing interface-valued compiler type graphs.
func NewStructLayout(schema types.TSharkStruct, order []int, receivers map[int]int) *StructLayout {
	layout := &StructLayout{}
	layout.Order = append([]int(nil), order...)
	for _, field := range schema.Fields {
		layout.Schema.Fields = append(layout.Schema.Fields, types.TSharkStructField{
			Name: field.Name, TypeName: field.TypeName, Identity: field.Identity,
			Mutable: field.Mutable, Optional: field.Optional,
		})
	}
	if len(receivers) > 0 {
		layout.Receivers = make(map[int]int, len(receivers))
		for field, slot := range receivers {
			layout.Receivers[field] = slot
		}
	}
	return layout
}

// A layout is metadata, not a source-language value. Implement Object so it can live in the constant pool. The compiler compares layouts separately.
func (*StructLayout) Type() types.ISharkType { return types.TSharkAny{} }
func (s *StructLayout) Inspect() string {
	result := fmt.Sprintf("%s order=%v", types.SharkDisplayType(s.Schema), s.Order)
	if len(s.Receivers) > 0 {
		result += fmt.Sprintf(" receivers=%v", s.Receivers)
	}
	return result
}

type Struct struct {
	Schema types.TSharkStruct
	Values []Object
}

func (s *Struct) Type() types.ISharkType { return s.Schema }
func (s *Struct) Inspect() string        { return s.inspect(make(map[*Struct]bool)) }
func (s *Struct) inspect(seen map[*Struct]bool) string {
	if seen[s] {
		return "<cycle>"
	}
	seen[s] = true
	defer delete(seen, s)
	parts := make([]string, len(s.Schema.Fields))
	for i, f := range s.Schema.Fields {
		value := "null"
		if i < len(s.Values) && s.Values[i] != nil {
			if nested, ok := s.Values[i].(*Struct); ok {
				value = nested.inspect(seen)
			} else {
				value = s.Values[i].Inspect()
			}
		}
		parts[i] = f.Name + ": " + value
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// The wire version belongs to the layout payload, not the outer bytecode.
const structLayoutWireVersion byte = 1

const (
	layoutMutable byte = 1 << iota
	layoutOptional
	layoutDistinctIdentity
)

// Stable wire tokens for type spellings. Append new tokens, never reorder them. This is a lossless spelling codec, not a second type checker.
// Literal ASCII (including punctuation and custom names) is stored as-is; 0xff escapes a literal high byte. Nested types retain their complete structural identity.
var layoutTypeTokens = [...]string{
	"any", "i64", "double", "bool", "string", "null", "array", "tuple",
	"hashmap", "func", "struct", "mut ", "->", "error", "closure", "builtin",
}

func appendLayoutString(dst []byte, value string) []byte {
	dst = binary.AppendUvarint(dst, uint64(len(value)))
	return append(dst, value...)
}

func appendLayoutType(dst []byte, value string) []byte {
	// Primitive types are a single token plus the length; compound types use the same tokens recursively in their canonical spelling.
	encoded := make([]byte, 0, len(value))
	for len(value) != 0 {
		matched := false
		for i, token := range layoutTypeTokens {
			if strings.HasPrefix(value, token) {
				encoded = append(encoded, byte(0x80+i))
				value = value[len(token):]
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		if value[0] >= 0x80 {
			encoded = append(encoded, 0xff)
		}
		encoded = append(encoded, value[0])
		value = value[1:]
	}
	dst = binary.AppendUvarint(dst, uint64(len(encoded)))
	return append(dst, encoded...)
}

// GobEncode prevents gob from reflecting over Schema, Fields, Order, Receivers and the compiler's type structs. Only the compact runtime payload is stored.
func (s *StructLayout) GobEncode() ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("nil struct layout")
	}
	n := len(s.Schema.Fields)
	if n > 65535 || len(s.Order) != n || len(s.Receivers) > n || s.Schema.Alias != "" {
		return nil, fmt.Errorf("invalid struct layout size or alias")
	}
	dst := binary.AppendUvarint([]byte{structLayoutWireVersion}, uint64(n))
	for _, field := range s.Schema.Fields {
		if field.Name == "" || field.TypeName == "" || field.Identity == "" || field.Type != nil || field.Infer {
			return nil, fmt.Errorf("invalid runtime field metadata: %q", field.Name)
		}
		var flags byte
		if field.Mutable {
			flags |= layoutMutable
		}
		if field.Optional {
			flags |= layoutOptional
		}
		if field.Identity != field.TypeName {
			flags |= layoutDistinctIdentity
		}
		dst = appendLayoutString(dst, field.Name)
		dst = append(dst, flags)
		dst = appendLayoutType(dst, field.TypeName)
		if flags&layoutDistinctIdentity != 0 {
			dst = appendLayoutType(dst, field.Identity)
		}
	}
	seen := make([]bool, n)
	for _, slot := range s.Order {
		if slot < 0 || slot >= n || seen[slot] {
			return nil, fmt.Errorf("invalid struct field permutation")
		}
		seen[slot] = true
		dst = binary.AppendUvarint(dst, uint64(slot))
	}
	for field, slot := range s.Receivers {
		if field < 0 || field >= n || slot < 0 {
			return nil, fmt.Errorf("invalid struct receiver")
		}
	}
	dst = binary.AppendUvarint(dst, uint64(len(s.Receivers)))
	// Map iteration is not stable. Write receiver pairs in declaration order.
	for field := 0; field < n; field++ {
		if slot, ok := s.Receivers[field]; ok {
			dst = binary.AppendUvarint(dst, uint64(field))
			dst = binary.AppendUvarint(dst, uint64(slot))
		}
	}
	return dst, nil
}

type layoutReader struct{ data []byte }

func (r *layoutReader) byte() (byte, error) {
	if len(r.data) == 0 {
		return 0, fmt.Errorf("truncated struct layout")
	}
	value := r.data[0]
	r.data = r.data[1:]
	return value, nil
}

func (r *layoutReader) number() (int, error) {
	value, n := binary.Uvarint(r.data)
	if n <= 0 || value > uint64(^uint(0)>>1) {
		return 0, fmt.Errorf("invalid struct layout integer")
	}
	r.data = r.data[n:]
	return int(value), nil
}

func (r *layoutReader) blob() ([]byte, error) {
	n, err := r.number()
	if err != nil || n > len(r.data) {
		return nil, fmt.Errorf("invalid struct layout string length")
	}
	value := r.data[:n]
	r.data = r.data[n:]
	return value, nil
}

func (r *layoutReader) typeName() (string, error) {
	data, err := r.blob()
	if err != nil {
		return "", err
	}
	var result strings.Builder
	for i := 0; i < len(data); i++ {
		b := data[i]
		switch {
		case b < 0x80:
			result.WriteByte(b)
		case b == 0xff:
			i++
			if i == len(data) {
				return "", fmt.Errorf("truncated struct type escape")
			}
			result.WriteByte(data[i])
		case int(b-0x80) < len(layoutTypeTokens):
			result.WriteString(layoutTypeTokens[b-0x80])
		default:
			return "", fmt.Errorf("unknown struct type token: %d", b)
		}
	}
	return result.String(), nil
}

// GobDecode reconstructs the existing VM metadata. Build a temporary layout so a corrupt payload cannot leave a partially updated receiver.
func (s *StructLayout) GobDecode(data []byte) error {
	r := layoutReader{data: data}
	version, err := r.byte()
	if err != nil || version != structLayoutWireVersion {
		return fmt.Errorf("unsupported struct layout wire version")
	}
	n, err := r.number()
	// Every nonempty field needs at least 5 bytes, plus one order entry. Check bounds before allocation, even for hostile/truncated bytecode.
	if err != nil || n > 65535 || n > len(r.data)/6 {
		return fmt.Errorf("invalid struct field count")
	}
	var decoded StructLayout
	if n > 0 {
		decoded.Schema.Fields = make([]types.TSharkStructField, n)
		decoded.Order = make([]int, n)
	}
	for i := range decoded.Schema.Fields {
		field := &decoded.Schema.Fields[i]
		name, err := r.blob()
		if err != nil || len(name) == 0 {
			return fmt.Errorf("invalid struct field name")
		}
		field.Name = string(name)
		flags, err := r.byte()
		if err != nil || flags & ^byte(layoutMutable|layoutOptional|layoutDistinctIdentity) != 0 {
			return fmt.Errorf("invalid struct field flags")
		}
		field.Mutable = flags&layoutMutable != 0
		field.Optional = flags&layoutOptional != 0
		field.TypeName, err = r.typeName()
		if err != nil || field.TypeName == "" {
			return fmt.Errorf("invalid struct field type")
		}
		field.Identity = field.TypeName
		if flags&layoutDistinctIdentity != 0 {
			field.Identity, err = r.typeName()
			if err != nil || field.Identity == "" {
				return fmt.Errorf("invalid struct field identity")
			}
		}
	}
	seen := make([]bool, n)
	for i := range decoded.Order {
		slot, err := r.number()
		if err != nil || slot >= n || seen[slot] {
			return fmt.Errorf("invalid struct field permutation")
		}
		seen[slot] = true
		decoded.Order[i] = slot
	}
	count, err := r.number()
	if err != nil || count > n || count > len(r.data)/2 {
		return fmt.Errorf("invalid struct receiver count")
	}
	if count > 0 {
		decoded.Receivers = make(map[int]int, count)
	}
	for i := 0; i < count; i++ {
		field, err := r.number()
		if err != nil || field >= n {
			return fmt.Errorf("invalid struct receiver field")
		}
		if _, exists := decoded.Receivers[field]; exists {
			return fmt.Errorf("duplicate struct receiver field")
		}
		slot, err := r.number()
		if err != nil {
			return err
		}
		decoded.Receivers[field] = slot
	}
	if len(r.data) != 0 {
		return fmt.Errorf("trailing struct layout data")
	}
	*s = decoded
	return nil
}
