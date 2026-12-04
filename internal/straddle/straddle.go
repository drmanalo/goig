package straddle

import "math"

// WorkingOrder is one order to place.
type WorkingOrder struct {
	Side       string  // BUY or SELL
	Level      float64 // entry, in IG level units
	StopLevel  float64
	LimitLevel float64
	Reference  string
}

// Reference is the IG deal reference for one leg, e.g. STRDL20261203L.
func Reference(day, side string) string {
	if side == "BUY" {
		return "STRDL" + day + "L"
	}
	return "STRDL" + day + "S"
}

// Straddle returns the buy and sell orders as array of WorkingOrder
func Straddle(a *PineAlert, factor float64) []WorkingOrder {
	digits := max(0, 5-int(math.Round(math.Log10(factor)))) // x1 -> 5 decimals, x10000 -> 1
	p := math.Pow(10, float64(digits))
	r := func(price float64) float64 { return math.Round(price*factor*p) / p }
	return []WorkingOrder{
		{"BUY", r(a.Long.Entry), r(a.Long.SL), r(a.Long.TP), Reference(a.Day, "BUY")},
		{"SELL", r(a.Short.Entry), r(a.Short.SL), r(a.Short.TP), Reference(a.Day, "SELL")},
	}
}
