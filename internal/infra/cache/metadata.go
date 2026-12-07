package cache

import (
	"container/list"
	"reflect"
	"strings"
	"sync"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
)

type metadataEntry struct {
	key   string
	info  dicom.Info
	bytes int
}

// Metadata accounts for the retained struct, strings and reference arrays.
// It never retains LUT/pixel buffers. A catalog is distinct from this reusable LRU.
type Metadata struct {
	mu          sync.Mutex
	order       list.List
	items       map[string]*list.Element
	limit, used int
}

func NewMetadata(limit int) *Metadata {
	return &Metadata{limit: max(limit, 0), items: make(map[string]*list.Element)}
}
func metadataCopy(info dicom.Info) dicom.Info {
	info.Format.Modality, info.Format.VOI, info.Format.Presentation = nil, nil, nil
	info.Format.VOIs = nil
	info.Format.Windows = append([]imaging.WindowPreset(nil), info.Format.Windows...)
	for n := range info.Format.Windows {
		p := &info.Format.Windows[n]
		p.Name = strings.Clone(p.Name)
		p.Function = strings.Clone(p.Function)
	}
	info.Format.Unit = strings.Clone(info.Format.Unit)
	info.Format.Function = strings.Clone(info.Format.Function)
	info.Format.Photometric = strings.Clone(info.Format.Photometric)
	info.Format.PresentationShape = strings.Clone(info.Format.PresentationShape)
	// Clone strings too: godicom may return slices backed by a larger header.
	v := reflect.ValueOf(&info).Elem()
	for n := 0; n < v.NumField(); n++ {
		if v.Field(n).Kind() == reflect.String {
			v.Field(n).SetString(strings.Clone(v.Field(n).String()))
		}
	}
	if info.References != nil {
		refs := make([]string, len(info.References))
		for i, s := range info.References {
			refs[i] = strings.Clone(s)
		}
		info.References = refs
	}
	return info
}
func metadataBytes(info dicom.Info) int {
	v := reflect.ValueOf(info)
	n := int(v.Type().Size()) + 128
	for i := 0; i < v.NumField(); i++ {
		if v.Field(i).Kind() == reflect.String {
			n += v.Field(i).Len()
		}
	}
	n += len(info.Format.Unit) + len(info.Format.Function)
	n += len(info.Format.Photometric) + len(info.Format.PresentationShape)
	for _, p := range info.Format.Windows {
		n += int(reflect.TypeFor[imaging.WindowPreset]().Size()) + len(p.Name) + len(p.Function)
	}
	for _, s := range info.References {
		n += len(s) + 16
	}
	return n
}
func (m *Metadata) Get(key string) (dicom.Info, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.items[key]; e != nil {
		m.order.MoveToFront(e)
		info := e.Value.(metadataEntry).info
		info.Format.Windows = append([]imaging.WindowPreset(nil), info.Format.Windows...)
		if info.References != nil {
			refs := make([]string, len(info.References))
			copy(refs, info.References)
			info.References = refs
		}
		return info, true
	}
	return dicom.Info{}, false
}
func (m *Metadata) Put(key string, info dicom.Info) {
	info = metadataCopy(info)
	n := metadataBytes(info) + len(key)
	m.mu.Lock()
	defer m.mu.Unlock()
	if old := m.items[key]; old != nil {
		m.remove(old)
	}
	if n > m.limit {
		return
	}
	for m.used > m.limit-n {
		m.remove(m.order.Back())
	}
	m.items[key] = m.order.PushFront(metadataEntry{key, info, n})
	m.used += n
}
func (m *Metadata) remove(e *list.Element) {
	v := e.Value.(metadataEntry)
	delete(m.items, v.key)
	m.used -= v.bytes
	m.order.Remove(e)
}
func (m *Metadata) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	clear(m.items)
	m.order.Init()
	m.used = 0
}
func (m *Metadata) Remove(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.items[key]; e != nil {
		m.remove(e)
	}
}
func (m *Metadata) Used() int { m.mu.Lock(); defer m.mu.Unlock(); return m.used }
func (m *Metadata) SetLimit(n int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.limit = max(n, 0)
	for m.used > m.limit {
		m.remove(m.order.Back())
	}
}
