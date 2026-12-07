package viewport

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// EdgeLabels returns the anatomical directions towards screen right and bottom.
func (v View) EdgeLabels(orientation string) (string, string) {
	parts := strings.Split(orientation, "\\")
	var col, row string
	switch len(parts) {
	case 2:
		col, row = parts[0], parts[1]
		for _, s := range []string{col, row} {
			if s == "" || len(s) > 3 || strings.Trim(s, "RLAPHF") != "" {
				return "", ""
			}
		}
	case 6:
		var cos [6]float64
		for n, s := range parts {
			x, e := strconv.ParseFloat(strings.TrimSpace(s), 64)
			if e != nil || math.IsNaN(x) || math.IsInf(x, 0) {
				return "", ""
			}
			cos[n] = x
		}
		vector := func(x []float64) string {
			m := x[0]*x[0] + x[1]*x[1] + x[2]*x[2]
			if math.Abs(m-1) > .02 {
				return ""
			}
			order := []int{0, 1, 2}
			sort.SliceStable(order, func(i, j int) bool { return math.Abs(x[order[i]]) > math.Abs(x[order[j]]) })
			var b strings.Builder
			for _, i := range order {
				if math.Abs(x[i]) < .001 {
					continue
				}
				if x[i] > 0 {
					b.WriteByte("LPH"[i])
				} else {
					b.WriteByte("RAF"[i])
				}
			}
			return b.String()
		}
		if math.Abs(cos[0]*cos[3]+cos[1]*cos[4]+cos[2]*cos[5]) > .02 {
			return "", ""
		}
		col, row = vector(cos[:3]), vector(cos[3:])
		if col == "" || row == "" {
			return "", ""
		}
	default:
		return "", ""
	}
	if v.FlipX {
		col = Opposite(col)
	}
	if v.FlipY {
		row = Opposite(row)
	}
	switch v.Turns % 4 {
	case 1:
		return Opposite(row), col
	case 2:
		return Opposite(col), Opposite(row)
	case 3:
		return row, Opposite(col)
	}
	return col, row
}
func Opposite(s string) string {
	return strings.NewReplacer("L", "R", "R", "L", "P", "A", "A", "P", "F", "H", "H", "F").Replace(s)
}
