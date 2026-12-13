package gallery

func stringKey(id string) string { return id }
func intKey(id int) int          { return id }

// Append-only histories reuse the index of each existing row.
func rowIndices(count int) []int {
	ids := make([]int, count)
	for i := range ids {
		ids[i] = i
	}
	return ids
}
