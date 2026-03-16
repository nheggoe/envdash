package util

// FoldLeft applies a binary function sequentially from the left
// to combine elements of a slice with an initial accumulator value.
func FoldLeft[A, B any](as []A, acc B, f func(acc B, next A) B) B {
	if len(as) == 0 {
		return acc
	}
	return FoldLeft[A, B](as[1:], f(acc, as[0]), f)
}

// ForAll checks if all elements in a slice satisfy a given
// predicate function and returns true if they do.
func ForAll[A any](as []A, predicate func(next A) bool) bool {
	return FoldLeft(as, true, func(acc bool, next A) bool {
		return acc && predicate(next)
	})
}

func Reduce[A any](as []A, reduce func(prev, next A) A) (_ A) {
	if len(as) == 0 {
		return
	}
	return FoldLeft(as[1:], as[0], reduce)
}

func Pipe[A, B, C any](f func(A) B, g func(B) C) func(A) C {
	// a => g(f(a))
	return func(a A) C { return g(f(a)) }
}

func AnyMatch[A any](as []A, predicate func(A) bool) bool {
	for _, a := range as {
		if predicate(a) {
			return true
		}
	}
	return false
}

func Map[A, B any](as []A, f func(A) B) []B {
	return FoldLeft(as, make([]B, 0), func(acc []B, next A) []B {
		return append(acc, f(next))
	})
}
