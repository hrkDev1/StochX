package internal

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/bytedance/sonic"
	"github.com/coder/websocket"
	"github.com/joho/godotenv"
)

func loadenv() {
	godotenv.Load(".env")
}

func reqq(symbol, period string, interval string) ([]byte, error) {
	base := "https://query1.finance.yahoo.com/v8/finance/chart/"
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	u.Path += symbol
	q := u.Query()
	q.Set("range", period)
	q.Set("interval", interval)
	u.RawQuery = q.Encode()
	ctx := context.Background()
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Print(err)
	}
	return body, err
}

func webconnect(url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	c, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		return nil, fmt.Errorf("dial error: %w", err)
	}
	defer c.CloseNow()

	readctx, readCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer readCancel()
	_, data, err := c.Read(readctx)
	if err != nil {
		log.Print(err)
	}

	_ = c.Close(websocket.StatusNormalClosure, "")
	return data, err
}

func FetchHistory(symbol, period, interval string) (*YahooResponse, error) {
	body, err := reqq(symbol, period, interval)
	if err != nil {
		log.Print(err)
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("empty history response")
	}

	var resp YahooResponse
	if err := sonic.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	return &resp, nil
}

func Norm(resp *YahooResponse) ([]Candle, error) {
	if resp == nil {
		return nil, fmt.Errorf("ni response")
	}

	if resp.Chart.Error != nil {
		return nil, fmt.Errorf("Yahoo error: %s", resp.Chart.Error.Description)
	}

	result := resp.Chart.Result[0]

	var adjClose []*float64
	if len(result.Indicators.AdjClose) > 0 {
		adjClose = result.Indicators.AdjClose[0].AdjClose
	}

	n := len(resp.Chart.Result[0].Timestamp)
	quote := resp.Chart.Result[0].Indicators.Quote[0]

	candles := make([]Candle, 0, n)

	for i := 1; i < n; i++ {
		if quote.Open[i] == nil || quote.High[i] == nil || quote.Low[i] == nil || quote.Close[i] == nil || quote.Volume[i] == nil {
			continue
		}
		candle := Candle{
			Timestamp: resp.Chart.Result[0].Timestamp[i],
			Open:      *quote.Open[i],
			High:      *quote.High[i],
			Low:       *quote.Low[i],
			Close:     *quote.Close[i],
			Volume:    *quote.Volume[i],
		}
		if i < len(adjClose) && adjClose[i] != nil {
			candle.AdjClose = *adjClose[i]
		}
		candles = append(candles, candle)

	}
	return candles, nil
}

func ValidateCandle(Candle []Candle) []Candle {
	n := len(Candle)
	for i := 0; i < n; i++ {
		if Candle[i].High < 0 || Candle[i].Low < 0 || Candle[i].Close < 0 || Candle[i].Open < 0 {
			Candle = append(Candle[:i], Candle[i+1:]...)
		}
		if Candle[i].High < Candle[i].Low || Candle[i].High < Candle[i].Open || Candle[i].High < Candle[i].Close {
			Candle = append(Candle[:i], Candle[i+1:]...)
		}
	}
	return Candle
}
