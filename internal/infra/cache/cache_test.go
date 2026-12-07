package cache

import (
	"testing"

	"dicomviewer/internal/domain/imaging"
)

func TestEviction(t *testing.T) {
	c := New(4)
	img := &imaging.Image{Data: make([]byte, 2)}
	c.Put("1", img)
	c.Put("2", img)
	if c.Get("1") != img {
		t.Fatal("copied")
	}
	c.Put("3", img)
	if c.Get("2") != nil || c.Used != 4 {
		t.Fatal(c.Used)
	}
	c.Put("3", &imaging.Image{Data: make([]byte, 5)})
	if c.Used != 2 {
		t.Fatal(c.Used)
	}
	c.Remove("1")
	if c.Used != 0 {
		t.Fatal(c.Used)
	}
}
func BenchmarkCacheAccess(b *testing.B) {
	c := New(32 << 20)
	c.Put("im", &imaging.Image{Data: make([]byte, 16)})
	for b.Loop() {
		c.Get("im")
	}
}
