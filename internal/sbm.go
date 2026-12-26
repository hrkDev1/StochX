package internal

import (
	"math"
	"math/rand/v2"
)

func SimulatePath(startPrice, mu, sigma float64, days int) []float64 {
	path := make([]float64, days+1)
	path[0] = startPrice

	tm := 1.0
	drift := (mu - 0.5*sigma*sigma) * tm
	vol := sigma * math.Sqrt(tm)

	for i := 1; i <= days; i++ {
		z := rand.NormFloat64()
		path[i] = path[i-1] * math.Exp(drift+vol*z)
	}

	return path
}
