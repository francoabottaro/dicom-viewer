package session

import "dicomviewer/internal/infra/filesystem"

// Catalog is an immutable clinical-order snapshot. Its slices are read-only;
// views share them until discovery publishes a replacement on the UI thread.
type Catalog struct {
	Groups  [][]filesystem.Item
	records map[string]catalogPosition
	origins map[string]filesystem.Item
}
type catalogPosition struct{ group, index, previous, next int }

func NewCatalog(items []filesystem.Item) *Catalog {
	c := &Catalog{records: make(map[string]catalogPosition, len(items)), origins: make(map[string]filesystem.Item)}
	c.Groups = filesystem.GroupSeries(items)
	for _, item := range items {
		c.origins[filesystem.OriginID(item)] = item
	}
	for g, items := range c.Groups {
		previous := -1
		for i, item := range items {
			c.records[item.RecordKey()] = catalogPosition{g, i, previous, -1}
			if !item.Opaque {
				previous = i
			}
		}
		next := -1
		for i := len(items) - 1; i >= 0; i-- {
			key := items[i].RecordKey()
			p := c.records[key]
			p.next = next
			c.records[key] = p
			if !items[i].Opaque {
				next = i
			}
		}
	}
	return c
}
func (c *Catalog) Lookup(key string) (filesystem.Item, bool) {
	p, ok := c.records[key]
	if !ok {
		return filesystem.Item{}, false
	}
	return c.Groups[p.group][p.index], true
}
func (c *Catalog) Origin(id string) (filesystem.Item, bool) { i, ok := c.origins[id]; return i, ok }
func (c *Catalog) Series(item filesystem.Item) []filesystem.Item {
	p, ok := c.records[item.RecordKey()]
	if !ok {
		return nil
	}
	return c.Groups[p.group]
}
func (c *Catalog) Position(item filesystem.Item) (int, int) {
	p, ok := c.records[item.RecordKey()]
	if !ok {
		return 0, 0
	}
	return p.index + 1, len(c.Groups[p.group])
}
func (c *Catalog) Next(item filesystem.Item, step int) (filesystem.Item, bool) {
	p, ok := c.records[item.RecordKey()]
	if !ok || step != 1 && step != -1 {
		return filesystem.Item{}, false
	}
	n := p.next
	if step < 0 {
		n = p.previous
	}
	if n < 0 {
		return filesystem.Item{}, false
	}
	return c.Groups[p.group][n], true
}
