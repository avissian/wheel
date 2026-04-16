package wheel

import "math/rand"

func computeWeights(items []Participant) []float64 {
	weights := make([]float64, len(items))
	for i, p := range items {
		weights[i] = 1.0 / float64(p.Hits+weightBase)
	}
	return weights
}

func weightedRandom(weights []float64) int {
	total := 0.0
	for _, w := range weights {
		total += w
	}
	r := rand.Float64() * total
	cumulative := 0.0
	for i, w := range weights {
		cumulative += w
		if r <= cumulative {
			return i
		}
	}
	return len(weights) - 1
}
