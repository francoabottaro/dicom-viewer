package pane

type DisplayChange uint8

const (
	ChangeWindow DisplayChange = 1 << iota
	ChangePreset
	ChangeLUT
	ChangeInvert
	ChangeAll = ChangeWindow | ChangePreset | ChangeLUT | ChangeInvert
)
