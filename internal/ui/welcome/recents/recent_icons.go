package recents

import (
	"fyne.io/fyne/v2"

	"dicomviewer/internal/ui/shared/components"
)

// Welcome resources retain their colors independently of the desktop theme.
var StarEmpty = fyne.NewStaticResource("Marcar favorito.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="M12 2 15 8.3 22 9.3 17 14.2 18.2 21.3 12 18 5.8 21.3 7 14.2 2 9.3 9 8.3Z" fill="none" stroke="#8a8a8a" stroke-width="1.5" stroke-linejoin="round"/></svg>`))
var StarFilled = fyne.NewStaticResource("Quitar favorito.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="M12 2 15 8.3 22 9.3 17 14.2 18.2 21.3 12 18 5.8 21.3 7 14.2 2 9.3 9 8.3Z" fill="#facc15" stroke="#facc15" stroke-width="1.5" stroke-linejoin="round"/></svg>`))

func RecentStar(favorite bool) fyne.Resource {
	if favorite {
		return StarFilled
	}
	return StarEmpty
}

var ZIPIcon = components.NewStrokeResource("ZIP", `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 20 20"><path d="M11 2H4v16h12V7Zm0 0v5h5M8 3v2m0 2v2m0 2v3" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/><rect x="6.5" y="13" width="3" height="3" rx=".5" fill="none" stroke="currentColor"/></svg>`)

var TrashIcon = components.LineIcon("Eliminar", "M4 6h16m-11 0V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7")

var PencilIcon = components.NewStrokeResource("Editar", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path d="m4 13 9-9 3 3-9 9H4zm7.5-7.5 3 3" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"/></svg>`)

var FolderIcon = components.LineIcon("Abrir", "M3 7a1 1 0 0 1 1-1h5l2 2h9a1 1 0 0 1 1 1v9H3z")
var GroupIcon = components.LineIcon("Agrupar", "M16 20v-2a3 3 0 0 0-3-3H7a3 3 0 0 0-3 3v2m16 0v-2a3 3 0 0 0-2-3m-5-5a3 3 0 1 1-6 0 3 3 0 0 1 6 0zm3-3a3 3 0 0 1 0 6")
var FavoriteFilterIcon = components.LineIcon("Favoritos", "m12 3 2.7 5.6 6.3.9-4.5 4.4 1 6.3-5.5-3-5.5 3 1-6.3L3 9.5l6.3-.9z")

var ChevronDown = components.LineIcon("Expandido", "m6 9 6 6 6-6")
var ChevronRight = components.LineIcon("Plegado", "m9 6 6 6-6 6")
