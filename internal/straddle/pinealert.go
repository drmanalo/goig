// The alert carries today's levels and the time the orders stop being valid:
//
//	{"secret": "...", "action": "open", "day": "20261203", "symbol": "GBPUSD",
//	 "expire": 1796292000000,
//	 "long":  {"entry": 1.30225, "sl": 1.29900, "tp": 1.30615},
//	 "short": {"entry": 1.29900, "sl": 1.30225, "tp": 1.29510}}
//
// expire is epoch milliseconds. Orders are as GOOD_TILL_DATE, so IG removes
// whatever has not filled by then. Closing the positions is a task for the trader.
package straddle

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ActionOpen is the only action the bridge trades
const ActionOpen = "open"

// ErrBadSecret is returned for incorrect secret
var ErrBadSecret = errors.New("bad secret")

// Leg is one side of the straddle from TradingView prices
type Leg struct {
	Entry float64 `json:"entry"`
	SL    float64 `json:"sl"`
	TP    float64 `json:"tp"`
}

// PineAlert is a webhook from straddle.pine
type PineAlert struct {
	Action string `json:"action"`
	Day    string `json:"day"`    // yyyyMMdd
	Expire int64  `json:"expire"` // epoch ms: the orders' time to live
	Long   Leg    `json:"long"`
	Short  Leg    `json:"short"`
	Symbol string `json:"symbol"`
	Secret string `json:"secret"`
}

// ParseAlert checks the secret, levels and expiry
func ParseAlert(body []byte, secret string) (*PineAlert, error) {
	var a PineAlert
	if err := json.Unmarshal(body, &a); err != nil {
		return nil, fmt.Errorf("not a valid alert: %w", err)
	}
	if secret == "" || subtle.ConstantTimeCompare([]byte(a.Secret), []byte(secret)) != 1 {
		return nil, ErrBadSecret
	}
	a.Secret = ""
	a.Symbol = strings.ToUpper(a.Symbol)
	if a.Action != ActionOpen {
		return &a, nil
	}

	if len(a.Day) != 8 || strings.Trim(a.Day, "0123456789") != "" {
		return nil, errors.New("day must be yyyyMMdd")
	}
	if a.Expire <= 0 {
		return nil, errors.New("expire (epoch ms) is required")
	}
	if l := a.Long; !(0 < l.SL && l.SL < l.Entry && l.Entry < l.TP) {
		return nil, errors.New("long needs 0 < sl < entry < tp")
	}
	if s := a.Short; !(0 < s.TP && s.TP < s.Entry && s.Entry < s.SL) {
		return nil, errors.New("short needs 0 < tp < entry < sl")
	}
	return &a, nil
}
