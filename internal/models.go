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

type Candle struct {
	Timestamp int64

	Open     float64
	High     float64
	Low      float64
	Close    float64
	AdjClose float64
	Volume   int64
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

type Models interface {
	calculate()
}

type YahooResponse struct {
	Chart YahooChart `json:"chart"`
}

type YahooChart struct {
	Result []YahooResult `json:"result"`
	Error  *YahooError   `json:"error"`
}

type YahooError struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type YahooResult struct {
	Meta       YahooMeta       `json:"meta"`
	Timestamp  []int64         `json:"timestamp"`
	Events     YahooEvents     `json:"events"`
	Indicators YahooIndicators `json:"indicators"`
}

type YahooMeta struct {
	Currency             string             `json:"currency"`
	Symbol               string             `json:"symbol"`
	ExchangeName         string             `json:"exchangeName"`
	FullExchangeName     string             `json:"fullExchangeName"`
	InstrumentType       string             `json:"instrumentType"`
	FirstTradeDate       int64              `json:"firstTradeDate"`
	RegularMarketTime    int64              `json:"regularMarketTime"`
	HasPrePostMarketData bool               `json:"hasPrePostMarketData"`
	GMTOffset            int                `json:"gmtoffset"`
	Timezone             string             `json:"timezone"`
	ExchangeTimezoneName string             `json:"exchangeTimezoneName"`
	RegularMarketPrice   float64            `json:"regularMarketPrice"`
	FiftyTwoWeekHigh     float64            `json:"fiftyTwoWeekHigh"`
	FiftyTwoWeekLow      float64            `json:"fiftyTwoWeekLow"`
	RegularMarketDayHigh float64            `json:"regularMarketDayHigh"`
	RegularMarketDayLow  float64            `json:"regularMarketDayLow"`
	RegularMarketVolume  int64              `json:"regularMarketVolume"`
	LongName             string             `json:"longName"`
	ShortName            string             `json:"shortName"`
	ChartPreviousClose   float64            `json:"chartPreviousClose"`
	PriceHint            int                `json:"priceHint"`
	CurrentTradingPeriod YahooTradingPeriod `json:"currentTradingPeriod"`
	DataGranularity      string             `json:"dataGranularity"`
	Range                string             `json:"range"`
	ValidRanges          []string           `json:"validRanges"`
}

type YahooTradingPeriod struct {
	Pre     YahooPeriod `json:"pre"`
	Regular YahooPeriod `json:"regular"`
	Post    YahooPeriod `json:"post"`
}

type YahooPeriod struct {
	Timezone  string `json:"timezone"`
	Start     int64  `json:"start"`
	End       int64  `json:"end"`
	GMTOffset int    `json:"gmtoffset"`
}

type YahooEvents struct {
	Dividends map[string]YahooDividend `json:"dividends"`
	Splits    map[string]YahooSplit    `json:"splits"`
}

type YahooDividend struct {
	Amount float64 `json:"amount"`
	Date   int64   `json:"date"`
}

type YahooSplit struct {
	Date        int64   `json:"date"`
	Numerator   float64 `json:"numerator"`
	Denominator float64 `json:"denominator"`
	SplitRatio  string  `json:"splitRatio"`
}

type YahooIndicators struct {
	Quote    []YahooQuote    `json:"quote"`
	AdjClose []YahooAdjClose `json:"adjclose"`
}

type YahooQuote struct {
	Open   []*float64 `json:"open"`
	High   []*float64 `json:"high"`
	Low    []*float64 `json:"low"`
	Close  []*float64 `json:"close"`
	Volume []*int64   `json:"volume"`
}

type YahooAdjClose struct {
	AdjClose []*float64 `json:"adjclose"`
}
