package util

func Map[A, B any](as []A, f func(A) B) []B {
	res := make([]B, len(as))
	for i, e := range as {
		res[i] = f(e)
	}
	return res
}

func Filter[A any](as []A, predicate func(A) bool) (acc []A) {
	for _, a := range as {
		if predicate(a) {
			acc = append(acc, a)
		}
	}
	return
}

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

func AnyMatch[A any](predicate func(A) bool, as ...A) bool {
	for _, a := range as {
		if predicate(a) {
			return true
		}
	}
	return false
}

func Curry[A, B, C any](f func(A, B) C) func(A) func(B) C {
	return func(a A) func(B) C {
		return func(b B) C {
			return f(a, b)
		}
	}
}
