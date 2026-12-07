package measurement

import (
	"errors"
	"math"
	"reflect"
	"sync"
	"testing"

	"dicomviewer/internal/domain/viewport"
)

func savedTestMark() Mark {
	return Mark{Kind: "Distancia", Confirmed: true, Points: []viewport.Point{{X: 1, Y: 2}, {X: 7, Y: 9}}}
}
func TestStoreIsolationVersionAndBudget(t *testing.T) {
	s := NewStore(4096)
	original := savedTestMark()
	saved, err := s.Save("slice-A", "v1", []Mark{original})
	if err != nil || saved[0].ID == 0 {
		t.Fatal(saved, err)
	}
	original.Points[0].X = 88
	saved[0].Points[0].Y = 99
	first := s.Load("slice-A", "v1")
	if first[0].Points[0] != (viewport.Point{X: 1, Y: 2}) {
		t.Fatal("snapshot aliases caller")
	}
	first[0].Points[0].X = 77
	if s.Load("slice-A", "v2") != nil || s.Load("slice-B", "v1") != nil {
		t.Fatal("wrong slice/version")
	}
	before := s.Load("slice-A", "v1")
	large := savedTestMark()
	large.Text = string(make([]byte, 4000))
	if _, err = s.Save("slice-A", "v1", []Mark{large}); !errors.Is(err, ErrStoreLimit) {
		t.Fatal("budget", err)
	}
	if !reflect.DeepEqual(before, s.Load("slice-A", "v1")) {
		t.Fatal("limit discarded confirmed mark")
	}
	broken := savedTestMark()
	broken.Points[0].X = math.NaN()
	if _, err = s.Save("slice-A", "v1", []Mark{broken}); !errors.Is(err, ErrInvalidMark) {
		t.Fatal(err)
	}
	broken = savedTestMark()
	broken.Confirmed = false
	if _, err = s.Save("slice-A", "v1", []Mark{broken}); !errors.Is(err, ErrInvalidMark) {
		t.Fatal("draft persisted")
	}
	if _, err = s.Save("slice-A", "v2", []Mark{savedTestMark()}); err != nil {
		t.Fatal(err)
	}
	if s.Load("slice-A", "v1") != nil {
		t.Fatal("old version resurrected")
	}
	s.Forget("slice-A")
	used, _ := s.Usage()
	if used != 0 {
		t.Fatal("forget memory", used)
	}
	s.Save("slice-A", "v3", []Mark{savedTestMark()})
	s.Clear()
	used, _ = s.Usage()
	if used != 0 || len(s.Load("slice-A", "v3")) != 0 {
		t.Fatal("clear")
	}
}
func TestStoreConcurrentSnapshots(t *testing.T) {
	s := NewStore(65536)
	var wg sync.WaitGroup
	for n := 0; n < 8; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if _, err := s.Save("slice", "v1", []Mark{savedTestMark()}); err != nil {
					t.Error(err)
				}
				_ = s.Load("slice", "v1")
				s.Usage()
			}
		}()
	}
	wg.Wait()
	if len(s.Load("slice", "v1")) != 1 {
		t.Fatal("concurrent loss")
	}
}
