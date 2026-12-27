package internal

import (
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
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

type MertonParams struct {
	Lambda   float64
	JumpMean float64
	JumpVol  float64
}

func poisson(rng *rand.Rand, lambda float64) int {
	L := math.Exp(-lambda)
	k := 0
	p := 1.0
	for p > L {
		k++
		p *= rng.Float64()
	}
	return k - 1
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

func SimulateMonteCarlo(simModel SimModel, logReturns []float64, startPrice, mu, sigma float64, days, numPaths int) [][]float64 {
	if numPaths <= 0 || days < 0 {
		return nil
	}
	paths := make([][]float64, numPaths)
	numWorkers := runtime.GOMAXPROCS(0)
	if numWorkers > numPaths {
		numWorkers = numPaths
	}

	tm := 1.0
	drift := (mu - 0.5*sigma*sigma) * tm
	vol := sigma * math.Sqrt(tm)

	numPairs := numPaths / 2
	var wg sync.WaitGroup
	wg.Add(numWorkers)

	var model SimModel

	for w := 0; w < numWorkers; w++ {
		startPair := (w * numPairs) / numWorkers
		endPair := ((w + 1) * numPairs) / numWorkers

		go func(start, end int, workerID uint64) {
			defer wg.Done()
			// Per-worker PRNG: zero contention
			rng := rand.New(rand.NewPCG(rand.Uint64(), workerID+1))
			switch model {
			case ModelBootstrap:
				nRet := len(logReturns)
				if nRet == 0 {
					return
				}
				blockSize := 5
				if blockSize > nRet {
					blockSize = nRet
				}
				maxStart := nRet - blockSize + 1

				for pair := start; pair < end; pair++ {
					p1 := make([]float64, days+1)
					p2 := make([]float64, days+1)
					p1[0] = startPrice
					p2[0] = startPrice

					for d := 1; d <= days; {
						s1 := rng.IntN(maxStart)
						s2 := rng.IntN(maxStart)
						for b := 0; b < blockSize && d <= days; b++ {
							p1[d] = p1[d-1] * math.Exp(logReturns[s1+b])
							p2[d] = p2[d-1] * math.Exp(logReturns[s2+b])
							d++
						}
					}

					paths[pair*2] = p1
					paths[pair*2+1] = p2
				}

			case ModelGBM:
				for pair := start; pair < end; pair++ {
					p1 := make([]float64, days+1)
					p2 := make([]float64, days+1)
					p1[0] = startPrice
					p2[0] = startPrice

					for d := 1; d <= days; d++ {
						z := rng.NormFloat64()
						p1[d] = p1[d-1] * math.Exp(drift+vol*z)
						p2[d] = p2[d-1] * math.Exp(drift-vol*z)
					}

					paths[pair*2] = p1
					paths[pair*2+1] = p2
				}

			case ModelMerton:
				mp := MertonParams{
					Lambda:   2.0 / 252.0, // ~2 jumps/year
					JumpMean: -0.02,       // -2% mean log jump
					JumpVol:  0.04,        // 4% jump std dev
				}
				k := math.Exp(mp.JumpMean+0.5*mp.JumpVol*mp.JumpVol) - 1.0
				drift := (mu - 0.5*sigma*sigma - mp.Lambda*k) * tm

				for pair := start; pair < end; pair++ {
					p1 := make([]float64, days+1)
					p2 := make([]float64, days+1)
					p1[0] = startPrice
					p2[0] = startPrice

					for d := 1; d <= days; d++ {
						z := rng.NormFloat64()
						jump1, jump2 := 0.0, 0.0
						if nJ := poisson(rng, mp.Lambda*tm); nJ > 0 {
							for j := 0; j < nJ; j++ {
								jump1 += mp.JumpMean + mp.JumpVol*rng.NormFloat64()
							}
						}
						if nJ := poisson(rng, mp.Lambda*tm); nJ > 0 {
							for j := 0; j < nJ; j++ {
								jump2 += mp.JumpMean + mp.JumpVol*rng.NormFloat64()
							}
						}
						p1[d] = p1[d-1] * math.Exp(drift+vol*z+jump1)
						p2[d] = p2[d-1] * math.Exp(drift-vol*z+jump2)
					}
					paths[pair*2] = p1
					paths[pair*2+1] = p2
				}

			case ModelHeston:
				hp := Defpar(sigma)
				sqrtDt := math.Sqrt(tm)
				hmm := math.Sqrt(1.0 - hp.Rho*hp.Rho)

				for pair := start; pair < end; pair++ {
					p1 := make([]float64, days+1)
					p2 := make([]float64, days+1)
					p1[0] = startPrice
					p2[0] = startPrice

					v1, v2 := hp.V0, hp.V0

					for d := 1; d <= days; d++ {
						z1 := rng.NormFloat64()
						z2 := rng.NormFloat64()

						zv1 := hp.Rho*z1 + hmm*z2
						v1Pos := v1
						if v1Pos < 0 {
							v1Pos = 0
						}
						sqrtV1 := math.Sqrt(v1Pos)
						p1[d] = p1[d-1] * math.Exp((mu-0.5*v1Pos)*tm+sqrtV1*sqrtDt*z1)
						v1 = v1 + hp.Kappa*(hp.Theta-v1Pos)*tm + hp.Xi*sqrtV1*sqrtDt*zv1

						zv2 := -zv1
						v2Pos := v2
						if v2Pos < 0 {
							v2Pos = 0
						}
						sqrtV2 := math.Sqrt(v2Pos)
						p2[d] = p2[d-1] * math.Exp((mu-0.5*v2Pos)*tm-sqrtV2*sqrtDt*z1)
						v2 = v2 + hp.Kappa*(hp.Theta-v2Pos)*tm + hp.Xi*sqrtV2*sqrtDt*zv2
					}
					paths[pair*2] = p1
					paths[pair*2+1] = p2
				}
			}
		}(startPair, endPair, uint64(w))
	}
	wg.Wait()

	if numPaths%2 == 1 {
		paths[numPaths-1] = SimulatePath(startPrice, mu, sigma, days)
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
