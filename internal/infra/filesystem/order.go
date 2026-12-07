package filesystem

import (
	"math"
	"strconv"
	"strings"
)

func geometryNumbers(text string, n int) ([]float64, bool) {
	parts := strings.Split(text, "\\")
	if len(parts) != n {
		return nil, false
	}
	v := make([]float64, n)
	for i, s := range parts {
		x, e := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if e != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, false
		}
		v[i] = x
	}
	return v, true
}

type stackOrder struct {
	orientation []float64
	valid       bool
}

func orderGroup(i Item) string {
	if i.Series == "" {
		return i.Key()
	}
	origin := i.Root
	if i.Member != "" {
		origin += "\x00" + i.Name
	}
	return origin + "\x00" + i.PatientKey() + "\x00" + i.Study + "\x00" + i.Series
}

// Pre-validate each entire series. Mixing a pairwise geometry/fallback comparator
// can violate transitivity when one slice lacks geometry.
func physicalOrder(items []Item) map[string]float64 {
	groups := map[string]*stackOrder{}
	positions := map[string]float64{}
	for _, item := range items {
		key := orderGroup(item)
		g := groups[key]
		iop, ok := geometryNumbers(item.ImageOrientation, 6)
		ipp, positionOK := geometryNumbers(item.ImagePosition, 3)
		if ok {
			var a, b, dot float64
			for n := range 3 {
				a += iop[n] * iop[n]
				b += iop[n+3] * iop[n+3]
				dot += iop[n] * iop[n+3]
			}
			ok = math.Abs(a-1) < 1e-4 && math.Abs(b-1) < 1e-4 && math.Abs(dot) < 1e-4
		}
		if g == nil {
			g = &stackOrder{orientation: iop, valid: true}
			groups[key] = g
		}
		if !ok || !positionOK || len(g.orientation) != 6 {
			g.valid = false
			continue
		}
		for n, x := range iop {
			if math.Abs(x-g.orientation[n]) > 1e-4 {
				g.valid = false
			}
		}
		normal := [3]float64{iop[1]*iop[5] - iop[2]*iop[4], iop[2]*iop[3] - iop[0]*iop[5], iop[0]*iop[4] - iop[1]*iop[3]}
		position := ipp[0]*normal[0] + ipp[1]*normal[1] + ipp[2]*normal[2]
		if math.IsNaN(position) || math.IsInf(position, 0) {
			g.valid = false
			continue
		}
		positions[item.Key()] = position
	}
	for _, item := range items {
		if !groups[orderGroup(item)].valid {
			delete(positions, item.Key())
		}
	}
	return positions
}
