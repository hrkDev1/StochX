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
		return nil, fmt.Errorf("parse error", err)
	}

	return &resp, nil
}
