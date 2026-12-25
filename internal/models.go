package internal

import (
	"math/rand/v2"
)

type SimulationInput struct {
	marketPrice float32
	LLP         float32
	ULP         float32
}

type SimulationConfig struct {
	alpha float32
	mu    float32
}

type SimulationResult struct {
	not float32
}

type sbmData struct {
	cp         float32
	drift      float32
	volatility float32
	t          float32 // step size
	z          float32 //random no
}

type requestData struct {
}

type tick struct {
	Id            string `json:"id"`
	Price         string `json:"price"`
	Time          int    `json:"time"`
	Currency      string `json:"currency"`
	Exchange      string `json:"exchange"`
	QuoteType     int    `json:"quote_type"`
	MarketHours   int    `json:"market_hours"`
	ChangePercent int    `json:"change_percent"`
	DayVolume     int    `json:"day_volume"`
	DayHigh       int    `json:"day_high"`
	DayLow        int    `json:"day_low"`
	Change        int    `json:"change"`
	OpenPrice     int    `json:"open_price"`
	LastSize      int    `json:"last_size"`
	PriceHint     int    `json:"price_hint"`
}

func randomNormalDistribution() float64 {
	return rand.NormFloat64()
}
