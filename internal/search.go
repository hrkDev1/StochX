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
)

type SearchResponse struct {
	Quotes []SearchResult `json:"quotes"`
}

type SearchResult struct {
	Symbol   string `json:"symbol"`    // "RELIANCE.NS"
	Name     string `json:"shortname"` // "Reliance Industries Limited"
	Exchange string `json:"exchDisp"`  // "NSE"
}

func Search(query string) ([]SearchResult, error) {
	bse := "https://query2.finance.yahoo.com/v1/finance/search"
	count := "6"
	u, err := url.Parse(bse)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("q", query)
	q.Set("quotesCount", count)
	q.Set("newsCount", "0")
	u.RawQuery = q.Encode()
	ctx := context.Background()
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		fmt.Print(err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	resp, err := client.Do(req)
	if err != nil {
		log.Print(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Print(err)
	}
	var sr SearchResponse
	err = sonic.Unmarshal(body, &sr)
	if err != nil {
		log.Print(err)
	}
	return sr.Quotes, nil
}
