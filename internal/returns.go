package internal

import "math"

func CalculateReturns(candles []Candle) []float64 {
	returns := make([]float64, 0, len(candles)-1)
	for i := 0; i < len(candles)-1; i++ {
		cp := candles[i].Close
		prePr := candles[i+1].Close
		ret := (prePr - cp) / cp
		returns = append(returns, ret)
	}
	return returns
}

func CalculateLogReturn(candles []Candle) []float64 {
	returns := make([]float64, 0, len(candles)-1)
	for i := 0; i < len(candles)-1; i++ {
		cp := candles[i].Close
		prePr := candles[i+1].Close
		ret := math.Log(prePr / cp)
		returns = append(returns, ret)
	}
	return returns
}
