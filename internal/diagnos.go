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

type MtestStats struct {
	Windows         int
	Hits            int
	Exceeds         int
	CoverageRate    float64
	VaR95ExceedRate float64
}

type BacktestResult struct {
	Windows   int
	Horizon   int
	GBM       MtestStats
	Bootstrap MtestStats
	Merton    MtestStats
	Heston    MtestStats
}

func ComputeConvergence(FinalPrices []float64, startPrice float64, checkpoints []int) []ConvPoint {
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

func RunBacktest(candles []Candle, trainDays, horizon, step, numPaths int) BacktestResult {
	res := BacktestResult{Horizon: horizon}
	if trainDays < 2 || horizon <= 0 || len(candles) < trainDays+horizon || step <= 0 || numPaths <= 0 {
		return res
	}

	eval := func(model SimModel, logRet []float64, startPrice, actualClose, mean, vol float64) (hit, exceed int) {
		paths := SimulateMonteCarlo(model, logRet, startPrice, mean, vol, horizon, numPaths)
		r := AnalyzeResults(paths, startPrice)
		if actualClose >= r.P5 && actualClose <= r.P95 {
			hit = 1
		}
		if actualClose < r.P5 {
			exceed = 1
		}
		return hit, exceed
	}

	var gbmH, gbmE, bsH, bsE, merH, merE, hesH, hesE int
	windows := 0

	for end := trainDays; end-1+horizon < len(candles); end += step {
		train := candles[end-trainDays : end]
		startPrice := train[len(train)-1].Close
		actualClose := candles[end-1+horizon].Close

		logRet := CalculateLogReturn(train)
		if len(logRet) < 2 {
			continue
		}
		mean := CalculateMean(logRet)
		vol := CalculateVolatility(logRet)

		h, e := eval(ModelGBM, logRet, startPrice, actualClose, mean, vol)
		gbmH += h
		gbmE += e

		h, e = eval(ModelBootstrap, logRet, startPrice, actualClose, mean, vol)
		bsH += h
		bsE += e

		h, e = eval(ModelMerton, logRet, startPrice, actualClose, mean, vol)
		merH += h
		merE += e

		h, e = eval(ModelHeston, logRet, startPrice, actualClose, mean, vol)
		hesH += h
		hesE += e

		windows++
	}

	if windows == 0 {
		return res
	}

	wf := float64(windows)
	res.Windows = windows
	res.GBM = MtestStats{Windows: windows, Hits: gbmH, Exceeds: gbmE, CoverageRate: float64(gbmH) / wf, VaR95ExceedRate: float64(gbmE) / wf}
	res.Bootstrap = MtestStats{Windows: windows, Hits: bsH, Exceeds: bsE, CoverageRate: float64(bsH) / wf, VaR95ExceedRate: float64(bsE) / wf}
	res.Merton = MtestStats{Windows: windows, Hits: merH, Exceeds: merE, CoverageRate: float64(merH) / wf, VaR95ExceedRate: float64(merE) / wf}
	res.Heston = MtestStats{Windows: windows, Hits: hesH, Exceeds: hesE, CoverageRate: float64(hesH) / wf, VaR95ExceedRate: float64(hesE) / wf}
	return res
}
