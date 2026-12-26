package main

import (
	"fmt"
	"log"

	"com.stochX/internal"
)

func main() {
	res, err := internal.FetchHistory("RELIANCE.NS", "1y", "1d")
	if err != nil {
		log.Fatalf("request issue: %v", err)
	}

	candles, err := internal.Norm(res)
	if err != nil {
		log.Fatalf("norm error: %v", err)
	}

	vc := internal.ValidateCandle(candles)
	logret := internal.CalculateLogReturn(vc)
	mean := internal.CalculateMean(logret)
	vol := internal.CalculateVolatility(logret)
	path := internal.SimulateMonteCarlo(vc[len(vc)-1].Close, mean, vol, 30, 1000)
	result := internal.AnalyzeResults(path, vc[len(vc)-1].Close)

	fmt.Printf("Start Price: %.2f\n", vc[len(vc)-1])
	fmt.Printf("%+v\n", result)
}
