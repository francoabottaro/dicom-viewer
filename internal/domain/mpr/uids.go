package mpr

import (
	"math/big"
)

func newUID(random func([]byte) (int, error)) (string, error) {
	var b [16]byte
	if _, e := random(b[:]); e != nil {
		return "", e
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return "2.25." + new(big.Int).SetBytes(b[:]).String(), nil
}
func (v *Volume) assignUIDs(random func([]byte) (int, error)) error {
	for p := Axial; p <= Sagittal; p++ {
		uid, e := newUID(random)
		if e != nil {
			return e
		}
		v.SeriesUID[p] = uid
		_, _, z, _ := p.Axes()
		for range v.Geometry.Dimensions[z] {
			uid, e = newUID(random)
			if e != nil {
				return e
			}
			v.UIDs[p] = append(v.UIDs[p], uid)
		}
	}
	return nil
}
