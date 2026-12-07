package imaging

import "math"

func MinimumWindow(fn string) float64 {
	if fn == "LINEAR_EXACT" || fn == "SIGMOID" {
		return math.SmallestNonzeroFloat64
	}
	return 1
}
