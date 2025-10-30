package function

import "testing"

func TestLowerBound(t *testing.T) {
	xs := []int{1, 3, 3, 5}
	i := LowerBound(xs, 3, func(a, b int) bool { return a < b })
	if i != 1 {
		t.Fatalf("want 1, got %d", i)
	}
}
