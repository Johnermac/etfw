package main

import (
	"log"
	"time"
)

const stateFile = "state.json"

func main() {
    state, err := LoadState(stateFile)
    if err != nil {
        log.Fatal(err)
    }

    failures := 0
    
    for symbol := range Thresholds {
        price, err := FetchPrice(symbol)
        if err != nil {
            log.Printf("price fetch failed for %s: %v", symbol, err)
            failures++
            continue
        }

        s, exists := state[symbol]
        if !exists {
            state[symbol] = &ETFState{
                Symbol:     symbol,
                PeakPrice: price,
                PeakDate:  time.Now(),
                Alerted:   make(map[string]bool),
            }
            continue
        }

        if price > s.PeakPrice {
            s.PeakPrice = price
            s.PeakDate = time.Now()
            s.Alerted = make(map[string]bool)
            continue
        }

        drawdown := Drawdown(price, s.PeakPrice)

        crossed := CheckThresholds(drawdown, Thresholds[symbol], s.Alerted)

        for _, t := range crossed {
            key := ThresholdKey(t)
            s.Alerted[key] = true

            msg := FormatAlert(
                symbol,
                t,
                price,
                s.PeakPrice,
            )

            if err := SendTelegram(msg); err != nil {
                log.Fatal(err)
            }
        }


    }

    if failures == len(Thresholds) {
        log.Fatal("all price fetches failed")
    }

    if err := SaveState(stateFile, state); err != nil {
        log.Fatal(err)
    }
}
