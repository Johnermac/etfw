package main

import "fmt"

func ThresholdKey(t float64) string {
    return fmt.Sprintf("%.0f", -t)
}

func CheckThresholds(
    drawdown float64,
    thresholds []float64,
    alerted map[string]bool,
) []float64 {

    crossed := []float64{}

    for _, t := range thresholds {
        key := ThresholdKey(t)

        if drawdown <= t && !alerted[key] {
            crossed = append(crossed, t)
        }
    }

    return crossed
}
