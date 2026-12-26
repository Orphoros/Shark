package bytecode

import (
	"bytes"
	"encoding/binary"
	"shark/code"
	"testing"
)

func TestRegressionBytecodeRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		typ  Type
		ins  code.Instructions
	}{
		{"normal empty", BcTypeNormal, nil}, {"normal instructions", BcTypeNormal, code.Instructions{byte(code.OpTrue), byte(code.OpPop)}},
		{"compressed empty", BcTypeCompressedBrotli, nil}, {"compressed instructions", BcTypeCompressedBrotli, code.Instructions{byte(code.OpTrue), byte(code.OpPop)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Version
			original := &Bytecode{Instructions: tt.ins}
			encoded, err := original.ToObj(tt.typ, v)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := FromBytes(encoded)
			if err != nil {
				t.Fatal(err)
			}
			if decoded == nil || !bytes.Equal(decoded.Instructions, tt.ins) || len(decoded.Constants) != 0 {
				t.Errorf("roundtrip mismatch: %+v", decoded)
			}
		})
	}
}

func TestRegressionBytecodeRejectMalformed(t *testing.T) {
	var v Version
	valid, err := (&Bytecode{Instructions: code.Instructions{byte(code.OpTrue), byte(code.OpPop)}}).ToObj(BcTypeNormal, v)
	if err != nil {
		t.Fatal(err)
	}
	badMagic := append(ObjCode(nil), valid...)
	badMagic[0] ^= 255
	headerOffset := len(magicNumber) + binary.Size(v) + binary.Size(BcTypeNormal)
	if headerOffset < 0 || len(valid) < headerOffset+8 {
		t.Fatal("unexpected header size")
	}
	negativeLength := append(ObjCode(nil), valid...)
	binary.BigEndian.PutUint64(negativeLength[headerOffset:], ^uint64(0))
	tests := []struct {
		name string
		data ObjCode
	}{
		{"empty", nil}, {"truncated magic", valid[:2]}, {"wrong magic", badMagic},
		{"truncated header", valid[:headerOffset+4]}, {"truncated payload", valid[:len(valid)-1]},
		{"negative payload length", negativeLength},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("invalid bytecode panicked: %v", r)
				}
			}()
			if got, err := FromBytes(tt.data); err == nil {
				t.Errorf("invalid bytecode accepted: %+v", got)
			}
		})
	}
}

func TestPayloadBounds(t *testing.T) {
	var v Version
	original, err := (&Bytecode{Instructions: code.Instructions{byte(code.OpTrue)}}).ToObj(BcTypeNormal, v)
	if err != nil {
		t.Fatal(err)
	}
	offset := len(magicNumber) + binary.Size(v) + binary.Size(BcTypeNormal)
	length := uint64(len(original) - offset - 8)
	tests := []struct {
		name      string
		size      uint64
		wantError bool
	}{
		{"exact length", length, false}, {"one beyond available", length + 1, true}, {"negative length", ^uint64(0), true}, {"max positive length", 1<<63 - 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := append(ObjCode(nil), original...)
			binary.BigEndian.PutUint64(data[offset:], tt.size)
			_, err := FromBytes(data)
			if (err != nil) != tt.wantError {
				t.Fatalf("err=%v, want error=%v", err, tt.wantError)
			}
		})
	}
}
