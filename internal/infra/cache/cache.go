// Package cache owns reusable pixel buffers under a byte budget. The UI owns one Cache.
package cache

import (
	"container/list"

	"dicomviewer/internal/domain/imaging"
)

type entry struct {
	key string
	img *imaging.Image
}
type Cache struct {
	order       list.List
	items       map[string]*list.Element
	Limit, Used int
}

func New(n int) *Cache { return &Cache{Limit: n, items: map[string]*list.Element{}} }
func (c *Cache) Get(k string) *imaging.Image {
	if e := c.items[k]; e != nil {
		c.order.MoveToFront(e)
		return e.Value.(entry).img
	}
	return nil
}
func (c *Cache) Remove(k string) {
	if e := c.items[k]; e != nil {
		c.Used -= e.Value.(entry).img.MemoryBytes()
		c.order.Remove(e)
		delete(c.items, k)
	}
}
func (c *Cache) Put(k string, i *imaging.Image) {
	c.Remove(k)
	if i.MemoryBytes() > c.Limit {
		return
	}
	for c.Used+i.MemoryBytes() > c.Limit {
		c.Remove(c.order.Back().Value.(entry).key)
	}
	c.items[k] = c.order.PushFront(entry{k, i})
	c.Used += i.MemoryBytes()
}
