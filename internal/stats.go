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

func CalculateDistributionStats(logReturns []float64, mean, vol float64) (float64, float64) {
	n := len(logReturns)
	if n < 4 || vol == 0 {
		return 0, 0
	}
	var m3, m4 float64
	for _, r := range logReturns {
		z := (r - mean) / vol
		z2 := z * z
		m3 += z2 * z
		m4 += z2 * z2
	}
	nf := float64(n)
	return m3 / nf, (m4 / nf) - 3.0
}
