package help

import (
	"testing"
	"time"
)

func TestDelayCancelAndExit(t *testing.T) {
	type event struct {
		id  uint64
		key string
	}
	events := make(chan event, 20)
	c := New(40*time.Millisecond, 20*time.Millisecond, func(id uint64, key string) { events <- event{id, key} })
	defer c.Close()
	c.Hover("MPR")
	c.Hover("Layout")
	select {
	case e := <-events:
		t.Fatal("early", e)
	case <-time.After(15 * time.Millisecond):
	}
	select {
	case e := <-events:
		if e.key != "Layout" || !c.Current(e.id) {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("missing help")
	}
	c.Leave()
	c.Immediate("Invertir")
	var last event
	select {
	case last = <-events:
		if last.key != "Invertir" {
			t.Fatal(last)
		}
	case <-time.After(time.Second):
		t.Fatal("immediate")
	}
	c.Leave()
	select {
	case e := <-events:
		if e.key != "" || c.Current(last.id) {
			t.Fatal("exit", e)
		}
	case <-time.After(time.Second):
		t.Fatal("missing exit")
	}
	c.Hover("MPR")
	c.Close()
	select {
	case e := <-events:
		t.Fatal("closed", e)
	case <-time.After(60 * time.Millisecond):
	}
}
