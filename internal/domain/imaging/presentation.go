package imaging

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"sync"
)

type WindowPreset struct {
	Name     string
	Window   Window
	Function string
}
type VOIPreset struct {
	Name string
	LUT  *LUT
}

// Display contains view-local choices, never patient identity or pixel data.
// Empty values mean the original supported DICOM presentation.
type Display struct {
	Preset, Function, Palette string
	VOI                       int
	ReversePalette            bool
}

// Prepare resolves statistics lazily in a worker. Once selected, callers keep
// the resulting window while navigating that series to avoid contrast pumping.
func (d Display) Prepare(ctx context.Context, i *Image, w Window, manual, invert bool) (Transform, error) {
	if (d.Preset == "auto" || d.Preset == "range") && !manual {
		s, err := i.Statistics(ctx)
		if err != nil {
			return Transform{}, err
		}
		w = s.Auto
		if d.Preset == "range" {
			w = s.Full
		}
		return Transform{Window: w, Function: "LINEAR", Invert: invert}, nil
	}
	if strings.HasPrefix(d.Preset, "voi:") && (d.VOI < 0 || d.VOI >= len(i.VOIs)) {
		if d.VOI == 0 && i.VOI != nil {
			return Transform{VOI: i.VOI, Invert: invert, Window: w}, nil
		}
		return Transform{}, errors.New("El corte no contiene la tabla VOI seleccionada")
	}
	return d.Resolve(i, w, manual, invert), nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func ValidWindow(w Window, fn string) bool {
	if !finite(w.Center) || !finite(w.Width) || math.Abs(w.Center) > 1e30 || w.Width > 1e30 {
		return false
	}
	switch fn {
	case "", "LINEAR":
		return w.Width >= 1
	case "LINEAR_EXACT", "SIGMOID":
		return w.Width > 0
	default:
		return false
	}
}

// ModalityRange describes the possible output domain, not a CT-specific unit.
func (f Format) ModalityRange() (float64, float64) {
	if f.Modality != nil {
		return 0, float64((uint32(1) << f.Modality.Bits) - 1)
	}
	lo, hi := 0, (1<<f.Stored)-1
	if f.Signed {
		lo, hi = -(1 << (f.Stored - 1)), (1<<(f.Stored-1))-1
	}
	a, b := f.modality(lo), f.modality(hi)
	return min(a, b), max(a, b)
}

type Statistics struct {
	Full, Auto Window
	Ready      bool
}

type imageStatistics struct {
	mu    sync.Mutex
	key   [32]byte
	value Statistics
}

var statisticsInit sync.Mutex

// Statistics retains only two windows; the bounded integer histogram is temporary.
// One immutable decoded image computes it at most once, shared by all its views.
func (i *Image) Statistics(ctx context.Context) (Statistics, error) {
	statisticsInit.Lock()
	if i.statistics == nil {
		i.statistics = &imageStatistics{}
	}
	state := i.statistics
	statisticsInit.Unlock()
	state.mu.Lock()
	defer state.mu.Unlock()
	key := formatDigest(i.Format)
	if state.value.Ready && key == state.key {
		return state.value, ctx.Err()
	}
	if i.Stored < 1 || i.Stored > 16 || (i.Allocated != 8 && i.Allocated != 16) || len(i.Data)%(i.Allocated/8) != 0 {
		return Statistics{}, errors.New("Dominio de intensidad inválido")
	}
	if i.High < i.Stored-1 || i.High >= i.Allocated || !finite(i.Slope) || !finite(i.Intercept) {
		return Statistics{}, errors.New("Geometría de muestra o modalidad inválida")
	}
	if i.Modality != nil && (len(i.Modality.Values) == 0 || i.Modality.Bits < 8 || i.Modality.Bits > 16) {
		return Statistics{}, errors.New("LUT de modalidad inválida")
	}
	hist := make([]uint64, 1<<i.Stored)
	shift := 0
	if i.Signed {
		shift = 1 << (i.Stored - 1)
	}
	for n := 0; n < len(i.Data)/(i.Allocated/8); n++ {
		if n%65536 == 0 && ctx.Err() != nil {
			return Statistics{}, ctx.Err()
		}
		v := i.Sample(i.word(n))
		if i.Padding && v >= i.PadMin && v <= i.PadMax {
			continue
		}
		hist[v+shift]++
	}
	type bin struct {
		value float64
		count uint64
	}
	bins := make([]bin, 0, len(hist))
	var count uint64
	for raw, n := range hist {
		if n > 0 {
			bins = append(bins, bin{i.modality(raw - shift), n})
			count += n
		}
	}
	if len(bins) == 0 {
		bins = append(bins, bin{0, 1})
		count = 1
	}
	sort.Slice(bins, func(a, b int) bool { return bins[a].value < bins[b].value })
	window := func(a, b float64) Window { return Window{(a + b + 1) / 2, max(1, b-a+1)} }
	lo, hi := bins[0].value, bins[len(bins)-1].value
	a, b := lo, hi
	// With fewer than100 samples there is no meaningful1% tail to discard.
	cut := count / 100
	var sum uint64
	for _, bin := range bins {
		sum += bin.count
		if sum > cut {
			a = bin.value
			break
		}
	}
	sum = 0
	for n := len(bins) - 1; n >= 0; n-- {
		sum += bins[n].count
		if sum > cut {
			b = bins[n].value
			break
		}
	}
	if ctx.Err() != nil {
		return Statistics{}, ctx.Err()
	}
	state.value = Statistics{Full: window(lo, hi), Auto: window(a, b), Ready: true}
	state.key = key
	return state.value, nil
}
