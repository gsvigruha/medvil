package util

import (
	"math/rand"
)

// RandomIndexWeighted picks a random index in proportion to the weights. It
// returns -1 only if there are no weights.
func RandomIndexWeighted(weights []float64) int {
	var sum = 0.0
	for _, w := range weights {
		sum += w
	}
	cutoff := rand.Float64() * sum
	var cnt = 0.0
	for i, w := range weights {
		cnt += w
		if cnt >= cutoff {
			return i
		}
	}
	// Reached if there are no weights, or if some of them are not finite
	return len(weights) - 1
}
