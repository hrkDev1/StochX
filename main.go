package main

import (
	"fmt"
	"log"
	"os"

	"com.stochX/internal"
	"com.stochX/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	res, err := internal.FetchHistory("RELIANCE.NS", "1y", "1d")
	if err != nil {
		log.Fatalf("request issue: %v", err)
	}

	m := tui.NewModel("RELIANCE.NS", 30, 1000)
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}

	candles, err := internal.Norm(res)
	if err != nil {
		log.Fatalf("norm error: %v", err)
	}

	vc := internal.ValidateCandle(candles)
	fmt.Printf("raw candles: %d | valid candles: %d\n", len(candles), len(vc))
	if len(vc) < 2 {
		log.Fatalf("STOPPED: need at least 2 valid candles, got %d", len(vc))
	}
	logret := internal.CalculateLogReturn(vc)
	mean := internal.CalculateMean(logret)
	vol := internal.CalculateVolatility(logret)
	path := internal.SimulateMonteCarlo(vc[len(vc)-1].Close, mean, vol, 30, 1000)
	if len(vc) < 2 {
		log.Fatalf("not enough valid candles: got %d", len(vc))
	}
	result := internal.AnalyzeResults(path, vc[len(vc)-1].Close)

	fmt.Printf("Start Price: %.2f\n", vc[len(vc)-1].Close)
	fmt.Printf("%+v\n", result)
}
