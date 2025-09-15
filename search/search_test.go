package search

import "testing"

func TestIndexOf(t *testing.T) {
	i := IndexOf([]int{10, 20, 30}, 20)
	if i != 1 {
		t.Fatalf("want 1, got %d", i)
	}
	if IndexOf([]string{"a", "b"}, "z") != -1 {
		t.Fatalf("want -1 when not found")
	}
}
