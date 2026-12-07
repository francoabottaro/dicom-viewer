package library

import "dicomviewer/internal/infra/filesystem"

func Scope(items []filesystem.Item, active *filesystem.Item, scope string, selected map[string]bool) []filesystem.Item {
	var out []filesystem.Item
	for _, i := range items {
		if scope == "Estudios seleccionados" {
			if selected[StudyKey(i)] {
				out = append(out, i)
			}
			continue
		}
		if active == nil || StudyKey(i) != StudyKey(*active) {
			continue
		}
		if scope == "Imagen activa" && i.Key() != active.Key() || scope == "Serie activa" && i.Series != active.Series {
			continue
		}
		out = append(out, i)
	}
	return out
}
func StudyKey(i filesystem.Item) string {
	// A temporary library and a read-only portable library may contain the same
	// UID. Selection/deletion must refer to the source visible in its patient tab.
	return filesystem.OriginID(i) + "\x00" + i.Study
}
