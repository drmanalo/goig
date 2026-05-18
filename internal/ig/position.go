package ig

import (
	"encoding/json"
	"fmt"
)

// openOrderPayload maps to the IG OTC position create request (Version 2).
//
// Constraints from the IG API:
//   - If limitDistance is set, forceOpen must be true
//   - If stopDistance is set, forceOpen must be true
//   - For MARKET orders: do not set level or quoteId
//   - Set only one of stopLevel or stopDistance
//   - Set only one of limitLevel or limitDistance
type openOrderPayload struct {
	CurrencyCode   string  `json:"currencyCode"`
	Direction      string  `json:"direction"`
	Epic           string  `json:"epic"`
	Expiry         string  `json:"expiry"`
	ForceOpen      bool    `json:"forceOpen"`
	GuaranteedStop bool    `json:"guaranteedStop"`
	LimitDistance  int     `json:"limitDistance,omitempty"`
	OrderType      string  `json:"orderType"`
	Size           float64 `json:"size"`
	StopDistance   int     `json:"stopDistance,omitempty"`
	TimeInForce    string  `json:"timeInForce,omitempty"`
}

// closeOrderPayload maps to the IG OTC position close request (Version 1, _method: DELETE).
type closeOrderPayload struct {
	DealId      string  `json:"dealId"`
	Direction   string  `json:"direction"`
	OrderType   string  `json:"orderType"`
	Size        float64 `json:"size"`
	TimeInForce string  `json:"timeInForce"`
}

type Market struct {
	Bid                      float64 `json:"bid"`
	Epic                     string  `json:"epic"`
	DelayTime                int     `json:"delayTime"`
	Expiry                   string  `json:"expiry"`
	High                     float64 `json:"high"`
	InstrumentName           string  `json:"instrumentName"`
	InstrumentType           string  `json:"instrumentType"`
	Low                      float64 `json:"low"`
	LotSize                  float64 `json:"lotSize"`
	NetChange                float64 `json:"netChange"`
	MarketStatus             string  `json:"marketStatus"`
	Offer                    float64 `json:"offer"`
	PercentageChange         float64 `json:"percentageChange"`
	ScalingFactor            int     `json:"scalingFactor"`
	StreamingPricesAvailable bool    `json:"streamingPricesAvailable"`
	UpdateTime               string  `json:"updateTime"`
	UpdateTimeUTC            string  `json:"updateTimeUTC"`
}

type Position struct {
	ContractSize         float64  `json:"contractSize"`
	ControlledRisk       bool     `json:"controlledRisk"`
	CreatedDate          string   `json:"createdDate"`
	CreatedDateUTC       string   `json:"createdDateUTC"`
	Currency             string   `json:"currency"`
	DealId               string   `json:"dealId"`
	DealReference        string   `json:"dealReference"`
	Direction            string   `json:"direction"`
	LimitLevel           float64  `json:"limitLevel"`
	LimitedRiskPremium   *int     `json:"limitedRiskPremium"`
	Level                float64  `json:"level"`
	Size                 float64  `json:"size"`
	StopLevel            float64  `json:"stopLevel"`
	TrailingStep         *int     `json:"trailingStep"`
	TrailingStopDistance *int     `json:"trailingStopDistance"`
}

type PositionResponse struct {
	Positions []struct {
		Market   Market   `json:"market"`
		Position Position `json:"position"`
	} `json:"positions"`
}

// TradingViewOrderRequest is the JSON payload sent by TradingView webhook alerts.
type TradingViewOrderRequest struct {
	Action        string  `json:"action"`        // "open", "close", or "positions"
	Currency      string  `json:"currency"`
	DealId        string  `json:"dealId"`
	Direction     string  `json:"direction"`     // "BUY" or "SELL"
	Epic          string  `json:"epic"`          // e.g. "CS.D.EURUSD.MINI.IP"
	LimitDistance int     `json:"limitDistance"`
	OrderType     string  `json:"orderType"`     // "MARKET"
	Size          float64 `json:"size"`
	StopDistance  int     `json:"stopDistance"`
	TimeInForce   string  `json:"timeInForce"`   // "FILL_OR_KILL"
}

func (c *IGClient) PlaceOrder(tor TradingViewOrderRequest) (string, error) {
	if err := c.EnsureAuthenticated(); err != nil {
		return "", err
	}

	order := openOrderPayload{
		CurrencyCode:   tor.Currency,
		Direction:      tor.Direction,
		Epic:           tor.Epic,
		Expiry:         "-",
		ForceOpen:      true,
		GuaranteedStop: false,
		LimitDistance:  tor.LimitDistance,
		OrderType:      "MARKET",
		Size:           tor.Size,
		StopDistance:   tor.StopDistance,
	}

	resp, err := c.do("POST", "/positions/otc", "2", order)
	if err != nil {
		return "", fmt.Errorf("place order request failed: %w", err)
	}
	if resp.IsError() {
		return "", fmt.Errorf("place order rejected (%d): %s", resp.StatusCode(), resp.String())
	}

	return resp.String(), nil
}

func (c *IGClient) CloseOrder(tor TradingViewOrderRequest) (string, error) {
	if err := c.EnsureAuthenticated(); err != nil {
		return "", fmt.Errorf("authentication failed: %w", err)
	}

	order := closeOrderPayload{
		DealId:      tor.DealId,
		Direction:   tor.Direction,
		OrderType:   "MARKET",
		Size:        tor.Size,
		TimeInForce: "FILL_OR_KILL",
	}

	// IG requires a POST with _method: DELETE header to close OTC positions
	resp, err := c.do("POST", "/positions/otc", "1", order, map[string]string{
		"_method": "DELETE",
	})
	if err != nil {
		return "", fmt.Errorf("close order request failed: %w", err)
	}
	if resp.IsError() {
		return "", fmt.Errorf("close order rejected (%d): %s", resp.StatusCode(), resp.String())
	}

	return resp.String(), nil
}

func (c *IGClient) Positions() (PositionResponse, error) {
	var pr PositionResponse

	if err := c.EnsureAuthenticated(); err != nil {
		return pr, fmt.Errorf("authentication failed: %w", err)
	}

	resp, err := c.do("GET", "/positions", "2", nil)
	if err != nil {
		return pr, fmt.Errorf("get positions request failed: %w", err)
	}
	if resp.IsError() {
		return pr, fmt.Errorf("get positions rejected (%d): %s", resp.StatusCode(), resp.String())
	}
	if err := json.Unmarshal(resp.Body(), &pr); err != nil {
		return pr, fmt.Errorf("decode positions response: %w", err)
	}

	return pr, nil
}
