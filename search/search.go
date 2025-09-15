package search

// IndexOf returns the index of target in a slice, or -1 if not found.
func IndexOf[T comparable](xs []T, target T) int {
	for i, v := range xs {
		if v == target {
			return i
		}
	}
	return -1
}
