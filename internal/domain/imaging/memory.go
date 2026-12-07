package imaging

// MemoryBytes includes original samples and retained lookup/preset data. The
// temporary histogram is released; shared aliases of the first VOI count once.
func (i *Image) MemoryBytes() int {
	n := len(i.Data)
	seen := make(map[*LUT]bool)
	add := func(l *LUT) {
		if l != nil && !seen[l] {
			seen[l] = true
			n += len(l.Values) * 2
		}
	}
	add(i.Modality)
	add(i.VOI)
	add(i.Presentation)
	for _, v := range i.VOIs {
		add(v.LUT)
		n += 32 + len(v.Name)
	}
	for _, w := range i.Windows {
		n += 64 + len(w.Name) + len(w.Function)
	}
	return n
}
