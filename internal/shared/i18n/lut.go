package i18n

// LUTPaletteLabel localizes the built-in palette names. Custom names are kept
// verbatim because they identify user-provided palette tables.
func LUTPaletteLabel(name string, tr func(string) string) string {
	switch name {
	case "", "Default":
		return tr("Predeterminado")
	case "Gray":
		return tr("Escala de grises")
	case "Hot Iron":
		return tr("Hierro caliente")
	case "Fire":
		return tr("Fuego")
	case "Ice":
		return tr("Hielo")
	case "Rainbow":
		return tr("Arcoíris")
	}
	return name
}

func VOIFunctionLabel(function string, tr func(string) string) string {
	switch function {
	case "", "LINEAR":
		return tr("Lineal")
	case "LINEAR_EXACT":
		return tr("Lineal exacta")
	case "SIGMOID":
		return tr("Sigmoide")
	}
	return function
}
