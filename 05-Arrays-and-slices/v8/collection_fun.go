package main

func Find[A any](collection []A, predicate func(A) bool) (value A, found bool) {
	for _, v := range collection {
		if predicate(v) {
			return v, true
		}
	}

	return
}

func Reduce[A, B any](collection []A, f func(B, A) B, initialValue B) B {
	result := initialValue

	for _, x := range collection {
		result = f(result, x)
	}

	return result
}
