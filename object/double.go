package object

import (
	"encoding/binary"
	"fmt"
	"math"
	"shark/types"
	"strconv"
)

type Double struct {
	Value float64
}

func (d *Double) Inspect() string { return strconv.FormatFloat(d.Value, 'f', -1, 64) }

func (d *Double) Type() types.ISharkType { return types.TSharkDouble{} }

func (d *Double) GobEncode() ([]byte, error) {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, math.Float64bits(d.Value))
	return buf, nil
}

func (d *Double) GobDecode(buf []byte) error {
	if len(buf) != 8 {
		return fmt.Errorf("invalid double payload length: %d", len(buf))
	}
	d.Value = math.Float64frombits(binary.BigEndian.Uint64(buf))
	return nil
}
