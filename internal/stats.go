package internal

import (
	"math"
)

func CalculateMean(returns []float64) float64 {
	var sum float64
	for i := 0; i < len(returns); i++ {
		sum += returns[i]
	}
	mean := sum / float64(len(returns))
	return mean
}

func CalculateVariance(returns []float64) float64 {
	mean := CalculateMean(returns)
	var sum float64
	for i := 0; i < len(returns); i++ {
		re := returns[i]
		val := (re - mean)
		val = val * val
		sum += val
	}
	av := sum / (float64(len(returns) - 1))
	return av
}

func CalculateVolatility(returns []float64) float64 {
	av := CalculateVariance(returns)
	hmm := math.Sqrt(av)
	return hmm
}

func AnnualVolatility(returns []float64) float64 {
	av := CalculateVolatility(returns)
	return av * math.Sqrt(252)
}
