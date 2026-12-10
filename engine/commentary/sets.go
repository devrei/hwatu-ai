package commentary

import (
	"maps"
	"slices"
)

// sortedKeys returns a set of numbers as a sorted list (a stable JSON shape).
func sortedKeys(m map[int]bool) []int {
	return slices.Sorted(maps.Keys(m))
}

func sortedTerms(m map[string]bool) []string {
	return slices.Sorted(maps.Keys(m))
}
