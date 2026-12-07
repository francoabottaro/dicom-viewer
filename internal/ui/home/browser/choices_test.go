package browser

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
)

// One allocator per selector rebuild: truncation is cached and each suffix
// continues from the last one, rather than rescanning every previous patient.
func newSeriesChoices(reserved ...string) func(string) string {
	used := make(map[string]bool, len(reserved))
	for _, label := range reserved {
		used[label] = true
	}
	next := make(map[string]int)
	compacted := make(map[string]string)
	return func(raw string) string {
		base, ok := compacted[raw]
		if !ok {
			base = compactSeriesChoice(raw)
			compacted[raw] = base
		}
		label := base
		n := max(next[base], 2)
		for used[label] {
			label = fmt.Sprintf("%s · %d", base, n)
			n++
		}
		next[base] = n
		used[label] = true
		return label
	}
}

func compactSeriesChoice(raw string) string {
	// Bound display work even for malformed metadata. The original stays intact.
	end, count := len(raw), 0
	for at := range raw {
		if count == 256 {
			end = at
			break
		}
		count++
	}
	text := strings.Join(strings.Fields(raw[:end]), " ")
	chars := []rune(text)
	low, high := 0, len(chars)
	for low < high {
		mid := (low + high + 1) / 2
		if fyne.MeasureText(string(chars[:mid]), 12, fyne.TextStyle{}).Width <= 170 {
			low = mid
		} else {
			high = mid - 1
		}
	}
	label := string(chars[:low])
	if low < len(chars) || end < len(raw) {
		label += "…"
	}
	return label
}
