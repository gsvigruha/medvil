package util

import (
	"math"
	"testing"
)

func TestRandomIndexWeightedEmpty(t *testing.T) {
	if i := RandomIndexWeighted(nil); i != -1 {
		t.Errorf("expected -1 without weights, got %d", i)
	}
}

func TestRandomIndexWeightedAlwaysInBounds(t *testing.T) {
	for _, weights := range [][]float64{
		{0}, {0, 0, 0}, {1}, {0.1, 5, 3}, {-1, -2}, {math.NaN()}, {1, math.NaN(), 2}, {math.Inf(1), 1}, {math.Inf(-1), math.Inf(1)},
	} {
		for n := 0; n < 200; n++ {
			if i := RandomIndexWeighted(weights); i < 0 || i >= len(weights) {
				t.Fatalf("index %d is out of bounds for %v", i, weights)
			}
		}
	}
}

func TestRandomIndexWeightedPrefersWeights(t *testing.T) {
	for n := 0; n < 200; n++ {
		// rand.Float64 can return exactly 0, which selects the first index
		if i := RandomIndexWeighted([]float64{0, 1, 0}); i == 2 {
			t.Fatal("index without weight selected after the total was reached")
		}
	}
}

func TestMinMax(t *testing.T) {
	if Min(1, 2) != 1 || Min(2, 1) != 1 || Max(1, 2) != 2 || Max(2, 1) != 2 {
		t.Error("wrong Min or Max")
	}
}
