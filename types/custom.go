package types

type TSharkCustom struct {
	ISharkType
	Enclosed ISharkType
	Name     string
}

func (t TSharkCustom) SharkTypeString() string { return t.Name }

func (t TSharkCustom) Is(sharkType ISharkType) bool {
	switch sharkType := sharkType.(type) {
	case TSharkCustom:
		return t.Name == sharkType.Name && t.Enclosed.Is(sharkType.Enclosed)
	default:
		return false
	}
}
