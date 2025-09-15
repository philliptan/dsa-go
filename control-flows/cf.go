package controlflows

// Max returns the max int; ok=false if empty.
func Max(xs []int) (max int, ok bool) {
	if len(xs) == 0 { // guard clause
		return 0, false
	}
	max = xs[0]
	for i := 1; i < len(xs); i++ { // classic index loop
		if xs[i] > max {
			max = xs[i]
		}
	}
	return max, true
}

// BinSearch returns the index of target in a sorted slice, or -1.
func BinSearch(xs []int, target int) int {
	lo, hi := 0, len(xs)-1
	for lo <= hi { // while-like
		mid := lo + (hi-lo)/2 // avoid overflow
		switch {
		case xs[mid] == target:
			return mid
		case xs[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}

// Find2D returns the first (r,c) where predicate is true, else (-1,-1).
func Find2D(grid [][]int, pred func(int) bool) (int, int) {
FOUND:
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			if pred(grid[r][c]) {
				break FOUND
			}
		}
	}
	if len(grid) == 0 {
		return -1, -1
	}
	for r := range grid {
		for c := range grid[r] {
			if pred(grid[r][c]) {
				return r, c
			}
		}
	}
	return -1, -1
}

// BAD: all pointers point to the same address.
func BadAddresses(xs []int) []*int {
	out := make([]*int, 0, len(xs))
	for _, v := range xs {
		out = append(out, &v) // v is reused each iteration
	}
	return out
}

// GOOD: take address of element by index.
func GoodAddresses(xs []int) []*int {
	out := make([]*int, 0, len(xs))
	for i := range xs {
		out = append(out, &xs[i])
	}
	return out
}
