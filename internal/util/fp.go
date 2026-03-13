package util

// FoldLeft applies a binary function sequentially from the left
// to combine elements of a slice with an initial accumulator value.
func FoldLeft[A, B any](as []A, acc B, f func(next A, acc B) B) B {
	if len(as) == 0 {
		return acc
	}
	return FoldLeft[A, B](as[1:], f(as[0], acc), f)
}

// ForAll checks if all elements in a slice satisfy a given
// predicate function and returns true if they do.
func ForAll[A any](as []A, predicate func(next A) bool) bool {
	return FoldLeft(
		as,
		true,
		func(next A, acc bool) bool {
			return acc && predicate(next)
		},
	)
}
