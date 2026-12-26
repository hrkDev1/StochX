package internal

import (
	"math"
	"math/rand/v2"
	"slices"
)

type SimulationResult struct {
	Mean              float64
	Median            float64
	P5                float64
	P95               float64
	ProfitProbability float64
	FinalPrice        []float64
	VaR95             float64
	VaR99             float64
	CVaR95            float64
	AvgMaxDrawdown    float64
	P95MaxDrawdown    float64
}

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

func SimulateMonteCarlo(startPrice, mu, sigma float64, days, numPaths int) [][]float64 {
	paths := make([][]float64, numPaths)
	for i := 0; i < numPaths; i++ {
		paths[i] = SimulatePath(startPrice, mu, sigma, days)
	}
	return paths
}

func AnalyzeResults(paths [][]float64, startPrice float64) SimulationResult {
	if len(paths) == 0 {
		return SimulationResult{}
	}

	finalPrice := make([]float64, len(paths))
	drawdowns := make([]float64, len(paths))
	for i, p := range paths {
		finalPrice[i] = p[len(p)-1]

		peak := p[0]
		maxDD := 0.0
		for _, price := range p[1:] {
			if price > peak {
				peak = price
			}
			if peak > 0 {
				dd := (peak - price) / peak
				if dd > maxDD {
					maxDD = dd
				}
			}
		}
		drawdowns[i] = maxDD

	}
	slices.Sort(finalPrice)
	slices.Sort(drawdowns)

	mean := CalculateMean(finalPrice)
	n := len(finalPrice)

	var median float64
	if n%2 == 0 {
		median = (finalPrice[n/2-1] + finalPrice[n/2]) / 2
	} else {
		median = finalPrice[n/2]
	}

	p1Idx := int(0.01 * float64(n))
	p5Idx := int(0.05 * float64(n))
	p95Idx := int(0.95 * float64(n))
	if p95Idx >= n {
		p95Idx = n - 1
	}

	p1 := finalPrice[p1Idx]
	med5 := finalPrice[p5Idx]
	med95 := finalPrice[p95Idx]

	y := 0
	for _, p := range finalPrice {
		if p > startPrice {
			y++
		}
	}
	profitProbability := float64(y) / float64(n)

	vaR95 := startPrice - med5
	vaR99 := startPrice - p1

	tailCount := p5Idx
	if tailCount < 1 {
		tailCount = 1
	}
	var tailSum float64
	for i := 0; i < tailCount; i++ {
		tailSum += finalPrice[i]
	}
	cvaR95 := startPrice - (tailSum / float64(tailCount))
	avgMaxDrawdown := CalculateMean(drawdowns)
	p95MaxDrawdown := drawdowns[p95Idx]

	return SimulationResult{
		Mean:              mean,
		Median:            median,
		P5:                med5,
		P95:               med95,
		ProfitProbability: profitProbability,
		FinalPrice:        finalPrice,
		VaR95:             vaR95,
		VaR99:             vaR99,
		CVaR95:            cvaR95,
		AvgMaxDrawdown:    avgMaxDrawdown,
		P95MaxDrawdown:    p95MaxDrawdown,
	}
}
