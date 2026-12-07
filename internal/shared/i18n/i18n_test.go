package i18n

import (
	"sync"
	"testing"
)

func TestDictionaryParityAndHotSwitch(t *testing.T) {
	es, en := Dictionary(ES), Dictionary(EN)
	if len(es) < 200 || len(es) != len(en) {
		t.Fatal("dictionary parity", len(es), len(en))
	}
	for k, v := range es {
		if v == "" || en[k] == "" {
			t.Fatal("missing", k)
		}
	}
	c := New(ES)
	var events []Language
	stop := c.Subscribe(func(lang Language) {
		events = append(events, lang)
		if c.Language() != lang {
			t.Fatal("callback held lock")
		}
	})
	if c.Text("Archivo") != "Archivo" || !c.SetLanguage(EN) || c.Text("Archivo") != "File" || c.Text("File") != "File" {
		t.Fatal("switch")
	}
	if c.SetLanguage("XX") || c.Language() != EN {
		t.Fatal("invalid language")
	}
	c.SetLanguage(ES)
	stop()
	c.SetLanguage(EN)
	if len(events) != 2 {
		t.Fatal(events)
	}
	es["Archivo"] = "bad"
	if Dictionary(ES)["Archivo"] != "Archivo" {
		t.Fatal("mutable dictionary")
	}
}
func TestConcurrentLanguageAccess(t *testing.T) {
	c := New(ES)
	var wg sync.WaitGroup
	for n := 0; n < 8; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				c.SetLanguage(EN)
				_ = c.Text("Mediciones")
				c.SetLanguage(ES)
			}
		}()
	}
	wg.Wait()
}
