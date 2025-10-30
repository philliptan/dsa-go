package function

import "errors"

// LowerBound returns the first index i where less(target, xs[i]) is false,
// i.e., the first element >= target if less is "a < b". Returns len(xs) if none.
func LowerBound[T any](xs []T, target T, less func(a, b T) bool) int {
	lo, hi := 0, len(xs)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if less(xs[mid], target) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// CountIf counts elements satisfying pred.
func CountIf[T any](xs []T, pred func(T) bool) int {
	n := 0
	for _, v := range xs {
		if pred(v) {
			n++
		}
	}
	return n
}

var ErrEmpty = errors.New("empty slice")

// Mean returns the arithmetic mean of xs.
func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty // guard clause
	}
	sum := 0.0
	for _, v := range xs {
		sum += v
	}
	return sum / float64(len(xs)), nil
}
