package imaging

import (
	"context"
	"crypto/sha256"
)

func ColorAt(p *Palette, index byte, reverse bool) RGB {
	if p != nil {
		return p.At(index, reverse)
	}
	if reverse {
		index = 255 - index
	}
	return RGB{index, index, index}
}

// ColorTable is allocated-word -> RGBA, with black padding independent of the
// palette's first color. Palette index inversion never complements RGB channels.
func (e *Engine) ColorTable(ctx context.Context, i *Image, t Transform, p *Palette, reverse bool) ([]byte, error) {
	key := transformDigest(i.Format, t)
	h := sha256.New()
	h.Write([]byte("RGBA"))
	h.Write(key[:])
	for n := 0; n < 256; n++ {
		c := ColorAt(p, byte(n), reverse)
		h.Write([]byte{c.R, c.G, c.B})
	}
	copy(key[:], h.Sum(nil))
	e.mu.Lock()
	if elem := e.items[key]; elem != nil {
		e.order.MoveToFront(elem)
		out := elem.Value.(tableEntry).values
		e.mu.Unlock()
		return out, ctx.Err()
	}
	e.mu.Unlock()
	gray, err := e.Table(ctx, i, t)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 4*len(gray))
	for raw, index := range gray {
		if raw%1024 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		out[4*raw+3] = 255
		v := i.Sample(uint16(raw))
		if i.Padding && v >= i.PadMin && v <= i.PadMax {
			continue
		}
		c := ColorAt(p, index, reverse)
		out[4*raw], out[4*raw+1], out[4*raw+2] = c.R, c.G, c.B
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if elem := e.items[key]; elem != nil {
		return elem.Value.(tableEntry).values, nil
	}
	bytes := len(out) + 128
	if bytes <= e.limit {
		for e.used+bytes > e.limit {
			elem := e.order.Back()
			old := elem.Value.(tableEntry)
			e.used -= len(old.values) + 128
			delete(e.items, old.key)
			e.order.Remove(elem)
		}
		e.items[key] = e.order.PushFront(tableEntry{key, out})
		e.used += bytes
	}
	return out, nil
}
