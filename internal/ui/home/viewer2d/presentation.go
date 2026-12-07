package viewer2d

import "dicomviewer/internal/domain/imaging"

type Presentation struct {
	Owner          string
	Image          *imaging.Image
	Modality       string
	Window         imaging.Window
	Manual, Invert bool
	Display        imaging.Display
}

func (v Presentation) voiFunction() string {
	if v.Display.Function != "" {
		return v.Display.Function
	}
	if v.Image != nil && v.Image.Function != "" {
		return v.Image.Function
	}
	return "LINEAR"
}
