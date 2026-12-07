package imaging

import (
	"fmt"
	"testing"
)

func BenchmarkDisplayTable(b *testing.B) {
	for _, bits := range []int{8, 12, 16} {
		b.Run(fmt.Sprint(bits), func(b *testing.B) {
			allocated := 16
			if bits == 8 {
				allocated = 8
			}
			i := &Image{Format: Format{Allocated: allocated, Stored: bits, High: bits - 1, Slope: 1}}
			tf := Transform{Window: Window{Center: 512, Width: 1024}, Function: "LINEAR"}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := i.BuildTable(b.Context(), tf); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
func BenchmarkDisplayTableCache(b *testing.B) {
	i := &Image{Format: Format{Allocated: 16, Stored: 12, High: 11, Slope: 1}}
	e := NewEngine(2 << 20)
	tf := Transform{Window: Window{Center: 2048, Width: 4096}, Function: "LINEAR"}
	e.Table(b.Context(), i, tf)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Table(b.Context(), i, tf)
	}
}
