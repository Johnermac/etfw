package main

type PriceProvider interface {
	Latest(symbol string) (float64, error)
}
