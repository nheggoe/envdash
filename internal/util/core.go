package util

func Reduce[A any](as []A, reduce func(prev, next A) A) (acc A) {
	if len(as) == 0 {
		return
	}
	acc = as[0]
	for _, a := range as[1:] {
		acc = reduce(acc, a)
	}
	return acc
}

func Compose[A, B, C any](f func(B) C, g func(A) B) func(A) C {
	return func(a A) C { return f(g(a)) }
}

// ForAll checks if all elements in a slice satisfy a given
// predicate function and returns true if they do.
func ForAll[A any](as []A, predicate func(next A) bool) bool {
	for _, e := range as {
		if !predicate(e) {
			return false
		}
	}
	return true
}
