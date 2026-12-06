package mapsext

import (
	"errors"
	"math/rand/v2"
)

func MustRandKey[K comparable, V any](m map[K]V) K {
	stop := rand.IntN(max(len(m), 1)) // nolint:gosec
	c := 0

	for k := range m {
		if c == stop {
			return k
		}

		c++
	}

	panic(errors.New("specified map dosn't contain any key"))
}
