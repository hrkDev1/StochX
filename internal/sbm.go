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
	finalPrice := make([]float64, len(paths))
	for i, p := range paths {
		finalPrice[i] = p[len(p)-1]
	}
	slices.Sort(finalPrice)

	mean := CalculateMean(finalPrice)
	n := len(finalPrice)
	var pos int
	if n%2 == 0 {
		pos = n / 2
	} else {
		pos = (n + 1) * 1 / 2
	}
	median := finalPrice[pos]
	med5 := finalPrice[int(0.05*float64(n))]
	med95 := finalPrice[int(0.95*float64(n))]
	y := 0
	for i := 0; i < n; i++ {
		if finalPrice[i] > startPrice {
			y += 1
		}
	}
	profitprobality := float64(y) / float64(len(finalPrice))
	return SimulationResult{
		Mean:              mean,
		Median:            median,
		P5:                med5,
		P95:               med95,
		ProfitProbability: profitprobality,
		FinalPrice:        finalPrice,
	}
}
