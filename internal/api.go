package internal

import (
	"context"
	"log"
	"net/http"
	"time"

	"gorilla/websocket"

	"github.com/bytedance/sonic"
	"github.com/coder/websocket"
)

func reqq() ([]byte, error) {
	ctx := context.Background()
	client := &http.Client{Timeout: 10 * time.Second}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer")
	resp, err := client.Do(req)
	defer resp.Body.Close()

	body, err := sonic.Marshal(resp.Body)
	return body, err
}

func webconnect(url string) ([]bytes, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	c, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		log.Fatal("dial error:", err)
	}
	defer c.CloseNow()

}
