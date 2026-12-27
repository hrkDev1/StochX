package internal

import (
	"math"
)

type ModelComp struct {
	GBM       SimulationResult
	Bootstrap SimulationResult
	Merton    SimulationResult
	Heston    SimulationResult
}

type ConvPoint struct {
	Paths             int
	Mean              float64
	ProfitProbability float64
	StdErrMean        float64
	CI95HalfWidth     float64
}

func ComputeConvergence(FinalPrices []float64, startPrice float64, checkpoints []int) []convPoint {
	n := len(FinalPrices)
	if n == 0 {
		return nil
	}

	var out []ConvPoint
	for _, cp := range checkpoints {
		if cp <= 0 || cp > n {
			continue
		}
		var sum, sumSq float64
		wins := 0
		for i := 0; i < cp; i++ {
			p := FinalPrices[i]
			sum += p
			sumSq += p * p
			if p > startPrice {
				wins++
			}
		}
		mean := sum / float64(cp)

		var variance float64
		if cp > 1 {
			variance = (sumSq - sum*sum/float64(cp)) / float64(cp-1)
			if variance < 0 {
				variance = 0
			}
		}
		se := math.Sqrt(variance / float64(cp))
		out = append(out, ConvPoint{
			Paths:             cp,
			Mean:              mean,
			ProfitProbability: float64(wins) / float64(cp),
			StdErrMean:        se,
			CI95HalfWidth:     1.96 * se,
		})

	}
	return out
}

func CompareModels(logReturns []float64, startPrice, mu, sigma float64, days, numPaths int) ModelComp {
	gbmPaths := SimulateMonteCarlo(ModelGBM, logReturns, startPrice, mu, sigma, days, numPaths)
	bsPaths := SimulateMonteCarlo(ModelBootstrap, logReturns, startPrice, mu, sigma, days, numPaths)
	mertonPaths := SimulateMonteCarlo(ModelMerton, logReturns, startPrice, mu, sigma, days, numPaths)
	hestonPaths := SimulateMonteCarlo(ModelHeston, logReturns, startPrice, mu, sigma, days, numPaths)

	return ModelComp{
		GBM:       AnalyzeResults(gbmPaths, startPrice),
		Bootstrap: AnalyzeResults(bsPaths, startPrice),
		Merton:    AnalyzeResults(mertonPaths, startPrice),
		Heston:    AnalyzeResults(hestonPaths, startPrice),
	}
}
