package types

type TSharkDouble struct {
	ISharkType
}

func (TSharkDouble) SharkTypeString() string { return "double" }

func (TSharkDouble) Is(sharkType ISharkType) bool {
	switch t := sharkType.(type) {
	case TSharkDouble:
		return true
	case TSharkVariadic:
		return t.Is(TSharkDouble{})
	default:
		return false
	}
}
