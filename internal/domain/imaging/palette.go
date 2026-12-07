package imaging

type RGB struct{ R, G, B uint8 }
type Palette struct {
	Name             string
	Values, Reversed [256]RGB
}

func (p *Palette) Prepare() {
	for i := range p.Values {
		p.Reversed[i] = p.Values[255-i]
	}
}
func (p *Palette) At(index byte, reverse bool) RGB {
	if reverse {
		return p.Reversed[index]
	}
	return p.Values[index]
}
