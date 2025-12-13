package main

func Drawdown(current, peak float64) float64 {
	return (current - peak) / peak * 100.0
}
