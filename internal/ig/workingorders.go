package ig

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// WorkingOrderRequest maps to the IG create working order request (POST /workingorders/otc, Version 2).
type WorkingOrderRequest struct {
	CurrencyCode   string  `json:"currencyCode"`
	DealReference  string  `json:"dealReference,omitempty"`
	Direction      string  `json:"direction"` // BUY or SELL
	Epic           string  `json:"epic"`
	Expiry         string  `json:"expiry"`
	ForceOpen      bool    `json:"forceOpen"`
	GoodTillDate   string  `json:"goodTillDate,omitempty"` // yyyy/MM/dd HH:mm:ss UTC, with GOOD_TILL_DATE
	GuaranteedStop bool    `json:"guaranteedStop"`
	Level          float64 `json:"level"`
	LimitLevel     float64 `json:"limitLevel,omitempty"`
	Size           float64 `json:"size"`
	StopLevel      float64 `json:"stopLevel,omitempty"`
	TimeInForce    string  `json:"timeInForce"` // GOOD_TILL_CANCELLED or GOOD_TILL_DATE
	Type           string  `json:"type"`        // LIMIT or STOP
}

// GoodTillDate formats an epoch-millisecond time the way IG's goodTillDate expects it.
func GoodTillDate(epochMs int64) string {
	return time.UnixMilli(epochMs).UTC().Format("2006/01/02 15:04:05")
}

// DealConfirmation is IG's verdict on a deal (GET /confirms/{dealReference}).
type DealConfirmation struct {
	DealId        string  `json:"dealId"`
	DealReference string  `json:"dealReference"`
	DealStatus    string  `json:"dealStatus"` // ACCEPTED or REJECTED
	Reason        string  `json:"reason"`
	Status        string  `json:"status"`
	Level         float64 `json:"level"`
}

type dealReference struct {
	DealReference string `json:"dealReference"`
}

// CreateWorkingOrder places a working order and returns IG's confirmation of it.
// A rejected order (e.g. price already past the level) is not an error: check DealStatus.
func (client *IGClient) CreateWorkingOrder(req WorkingOrderRequest) (DealConfirmation, error) {
	var ref dealReference
	if err := client.call("POST", "/workingorders/otc", "2", req, &ref); err != nil {
		return DealConfirmation{}, fmt.Errorf("create working order: %w", err)
	}
	return client.Confirm(ref.DealReference)
}

// confirmWait is how long Confirm waits between tries while IG has not recorded the deal yet.
var confirmWait = 300 * time.Millisecond

// Confirm fetches the confirmation of a deal.
// IG can take a moment to record one, so a 404 is retried a few times.
func (client *IGClient) Confirm(ref string) (DealConfirmation, error) {
	var dc DealConfirmation
	if ref == "" {
		return dc, errors.New("IG returned no deal reference")
	}
	var err error
	for try := 0; try < 5; try++ {
		if try > 0 {
			time.Sleep(confirmWait)
		}
		err = client.call("GET", "/confirms/"+url.PathEscape(ref), "1", nil, &dc)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound {
			break
		}
	}
	if err != nil {
		return dc, fmt.Errorf("confirm %s: %w", ref, err)
	}
	return dc, nil
}
