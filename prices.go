package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func FetchPrice(symbol string) (float64, error) {
    url := fmt.Sprintf(
        "https://query1.finance.yahoo.com/v8/finance/chart/%s?interval=1d&range=1mo",
        symbol,
    )

    var httpClient = &http.Client{
        Timeout: 10 * time.Second,
    }

    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return 0, err
    }

    req.Header.Set("User-Agent", "etfw/1.0")

    resp, err := httpClient.Do(req)
    if err != nil {
        return 0, err
    }

    defer resp.Body.Close()

    if resp.StatusCode != 200 {
        return 0, fmt.Errorf("bad status: %d", resp.StatusCode)
    }

    var data struct {
        Chart struct {
            Result []struct {
                Indicators struct {
                    Adjclose []struct {
                        Adjclose []float64 `json:"adjclose"`
                    } `json:"adjclose"`
                } `json:"indicators"`
            } `json:"result"`
        } `json:"chart"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
        return 0, err
    }

    prices := data.Chart.Result[0].Indicators.Adjclose[0].Adjclose
    if len(prices) == 0 {
        return 0, fmt.Errorf("no price data")
    }

    return prices[len(prices)-1], nil
}
