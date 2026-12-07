// Package i18n owns presentation strings only; DICOM values and action IDs are never translated.
package i18n

import (
	"embed"
	"encoding/json"
	"sync"
)

type Language string

const (
	ES Language = "ES"
	EN Language = "EN"
)

//go:embed dictionaries.json
var resources embed.FS
var dictionaries = load()

func load() map[Language]map[string]string {
	data, err := resources.ReadFile("dictionaries.json")
	if err != nil {
		panic(err)
	}
	var english map[string]string
	if err = json.Unmarshal(data, &english); err != nil {
		panic(err)
	}
	spanish := make(map[string]string, len(english))
	for key := range english {
		spanish[key] = key
	}
	return map[Language]map[string]string{ES: spanish, EN: english}
}
func Dictionary(lang Language) map[string]string {
	out := map[string]string{}
	for k, v := range dictionaries[lang] {
		out[k] = v
	}
	return out
}

type Catalog struct {
	mu        sync.RWMutex
	language  Language
	sequence  uint64
	listeners map[uint64]func(Language)
}

func New(lang Language) *Catalog {
	if lang != EN {
		lang = ES
	}
	return &Catalog{language: lang, listeners: map[uint64]func(Language){}}
}
func (c *Catalog) Language() Language { c.mu.RLock(); defer c.mu.RUnlock(); return c.language }
func (c *Catalog) Text(key string) string {
	c.mu.RLock()
	lang := c.language
	c.mu.RUnlock()
	return Text(lang, key)
}

// Text also accepts a previously localized UI string for in-place relocalization.
func Text(lang Language, key string) string {
	if _, ok := dictionaries[ES][key]; !ok {
		for es, en := range dictionaries[EN] {
			if en == key {
				key = es
				break
			}
		}
	}
	if value, ok := dictionaries[lang][key]; ok {
		return value
	}
	return key
}
func (c *Catalog) SetLanguage(lang Language) bool {
	if lang != ES && lang != EN {
		return false
	}
	c.mu.Lock()
	if c.language == lang {
		c.mu.Unlock()
		return false
	}
	c.language = lang
	listeners := make([]func(Language), 0, len(c.listeners))
	for _, f := range c.listeners {
		listeners = append(listeners, f)
	}
	c.mu.Unlock()
	for _, f := range listeners {
		f(lang)
	}
	return true
}

// Subscribers are called outside the lock. GUI subscribers must dispatch to their event loop.
func (c *Catalog) Subscribe(f func(Language)) func() {
	c.mu.Lock()
	c.sequence++
	id := c.sequence
	c.listeners[id] = f
	c.mu.Unlock()
	return func() { c.mu.Lock(); delete(c.listeners, id); c.mu.Unlock() }
}
