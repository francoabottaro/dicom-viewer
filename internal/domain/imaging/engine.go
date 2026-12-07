package imaging

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash"
	"math"
	"strconv"
	"strings"
	"sync"
)

type Transform struct {
	Window   Window
	Function string
	VOI      *LUT
	Invert   bool
}

// Resolve selects a single VOI alternative. Window presets precede VOI tables
// in the original presentation; a manual gesture always selects a window.
func (d Display) Resolve(i *Image, w Window, manual, invert bool) Transform {
	t := Transform{Window: w, Function: d.Function, Invert: invert}
	if strings.HasPrefix(d.Preset, "voi:") && d.VOI >= 0 && d.VOI < len(i.VOIs) {
		t.VOI = i.VOIs[d.VOI].LUT
	} else if !manual {
		t.Window = i.Default
		t.Function = i.Function
		if !ValidWindow(i.Window, i.Function) {
			t.VOI = i.VOI
		}
	}
	return t
}

// BuildTable is the only scalar intensity pipeline used by2D/MPR and the legacy
// Table adapter. Samples remain native until the final eight-bit display value.
func (i *Image) BuildTable(ctx context.Context, t Transform) ([]byte, error) {
	if (i.Allocated != 8 && i.Allocated != 16) || i.Stored < 1 || i.Stored > i.Allocated || i.High < i.Stored-1 || i.High >= i.Allocated || t.VOI == nil && !ValidWindow(t.Window, t.Function) {
		return nil, errors.New("Transformación de intensidad inválida")
	}
	if !finite(i.Slope) || !finite(i.Intercept) {
		return nil, errors.New("Transformación de modalidad no finita")
	}
	for _, l := range []*LUT{i.Modality, t.VOI, i.Presentation} {
		if l == nil {
			continue
		}
		if len(l.Values) == 0 || len(l.Values) > 65536 || l.Bits < 8 || l.Bits > 16 {
			return nil, errors.New("Tabla DICOM inválida")
		}
		for _, v := range l.Values {
			if uint32(v) >= (uint32(1) << l.Bits) {
				return nil, errors.New("Valor LUT fuera del rango")
			}
		}
	}
	out := make([]byte, 1<<i.Allocated)
	for n := range out {
		if n%1024 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		v := i.Sample(uint16(n))
		if i.Padding && v >= i.PadMin && v <= i.PadMax {
			continue
		}
		x := i.modality(v)
		var y float64
		if t.VOI != nil {
			y = t.VOI.value(x) / float64((uint32(1)<<t.VOI.Bits)-1)
		} else {
			y = contrast(x, t.Window, t.Function)
		}
		if p := i.Presentation; p != nil {
			y = p.value(float64(p.First)+math.Round(y*float64(len(p.Values)-1))) / float64((uint32(1)<<p.Bits)-1)
		}
		if i.Negative != t.Invert {
			y = 1 - y
		}
		out[n] = byte(math.Round(255 * y))
	}
	return out, nil
}

type digest struct{ hash.Hash }

func (d digest) number(n uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], n)
	d.Write(b[:])
}
func (d digest) text(s string) { d.number(uint64(len(s))); d.Write([]byte(s)) }
func (d digest) lut(l *LUT) {
	if l == nil {
		d.number(0)
		return
	}
	d.number(1)
	d.number(uint64(l.First))
	d.number(uint64(l.Bits))
	d.number(uint64(len(l.Values)))
	var buf [2048]byte
	for start := 0; start < len(l.Values); start += len(buf) / 2 {
		n := min(len(buf)/2, len(l.Values)-start)
		for j := 0; j < n; j++ {
			binary.LittleEndian.PutUint16(buf[2*j:], l.Values[start+j])
		}
		d.Write(buf[:2*n])
	}
}
func addFormat(d digest, f Format) {
	for _, n := range []int{f.Allocated, f.Stored, f.High, f.PadMin, f.PadMax} {
		d.number(uint64(n))
	}
	for _, b := range []bool{f.Signed, f.Negative, f.Padding} {
		if b {
			d.number(1)
		} else {
			d.number(0)
		}
	}
	d.number(math.Float64bits(f.Slope))
	d.number(math.Float64bits(f.Intercept))
	d.text(f.Photometric)
	d.text(f.PresentationShape)
	d.lut(f.Modality)
	d.lut(f.Presentation)
}
func formatDigest(f Format) [32]byte {
	d := digest{sha256.New()}
	addFormat(d, f)
	var sum [32]byte
	copy(sum[:], d.Sum(nil))
	return sum
}
func transformDigest(f Format, t Transform) [32]byte {
	d := digest{sha256.New()}
	addFormat(d, f)
	d.number(math.Float64bits(t.Window.Center))
	d.number(math.Float64bits(t.Window.Width))
	d.text(t.Function)
	d.lut(t.VOI)
	if t.Invert {
		d.number(1)
	} else {
		d.number(0)
	}
	var sum [32]byte
	copy(sum[:], d.Sum(nil))
	return sum
}

type tableEntry struct {
	key    [32]byte
	values []byte
}

// Engine caches immutable output tables by content, never by patient identity or
// pointer address. All worker threads share this byte-bounded LRU safely.
type Engine struct {
	mu          sync.Mutex
	order       list.List
	items       map[[32]byte]*list.Element
	limit, used int
}

func NewEngine(bytes int) *Engine {
	return &Engine{items: make(map[[32]byte]*list.Element), limit: max(0, bytes)}
}
func (e *Engine) Table(ctx context.Context, i *Image, t Transform) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	key := transformDigest(i.Format, t)
	e.mu.Lock()
	if elem := e.items[key]; elem != nil {
		e.order.MoveToFront(elem)
		v := elem.Value.(tableEntry).values
		e.mu.Unlock()
		return v, nil
	}
	e.mu.Unlock()
	v, err := i.BuildTable(ctx, t)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if elem := e.items[key]; elem != nil {
		return elem.Value.(tableEntry).values, nil
	}
	bytes := len(v) + 128
	if bytes <= e.limit {
		for e.used+bytes > e.limit {
			elem := e.order.Back()
			old := elem.Value.(tableEntry)
			e.used -= len(old.values) + 128
			delete(e.items, old.key)
			e.order.Remove(elem)
		}
		e.items[key] = e.order.PushFront(tableEntry{key, v})
		e.used += bytes
	}
	return v, nil
}
func (e *Engine) Clear() {
	e.mu.Lock()
	defer e.mu.Unlock()
	clear(e.items)
	e.order.Init()
	e.used = 0
}
func (e *Engine) Used() int { e.mu.Lock(); defer e.mu.Unlock(); return e.used }

func TableBudget(low bool) int {
	if low {
		return 128 << 10
	}
	if strconv.IntSize == 32 {
		return 512 << 10
	}
	return 2 << 20
}
func (e *Engine) SetLimit(bytes int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.limit = max(0, bytes)
	for e.used > e.limit {
		elem := e.order.Back()
		old := elem.Value.(tableEntry)
		e.used -= len(old.values) + 128
		delete(e.items, old.key)
		e.order.Remove(elem)
	}
}
