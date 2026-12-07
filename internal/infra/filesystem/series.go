package filesystem

// GroupSeries builds clinical-order slices once, with exact capacities. Callers
// share those immutable slices; no index/navigation maps are needed by a model-only consumer.
func GroupSeries(items []Item) [][]Item {
	ids := make([]string, len(items))
	counts := make(map[string]int)
	for i, item := range items {
		ids[i] = SeriesID(item)
		counts[ids[i]]++
	}
	groups := make([][]Item, 0, len(counts))
	byID := make(map[string]int, len(counts))
	for id, n := range counts {
		byID[id] = len(groups)
		groups = append(groups, make([]Item, 0, n))
	}
	for i, item := range items {
		g := byID[ids[i]]
		groups[g] = append(groups[g], item)
	}
	for _, group := range groups {
		Sort(group)
	}
	return groups
}
