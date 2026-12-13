package workbench

func stringKey(id string) string { return id }
func intKey(id int) int          { return id }

// Append-only histories reuse the index of each existing row.
func rowIndices(start, count int) []int {
	ids := make([]int, count)
	for i := range ids {
		ids[i] = start + i
	}
	return ids
}
