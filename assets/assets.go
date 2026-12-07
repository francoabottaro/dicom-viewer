package assets

import "embed"

//go:embed icon.png
var Icon []byte

//go:embed THIRD_PARTY.txt
var Notices string

//go:embed toolbar/*.svg
var ToolbarIcons embed.FS
