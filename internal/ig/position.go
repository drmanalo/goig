package ig

import "fmt"

// openOrderPayload maps to the IG OTC position create request (Version 2).
//
// constraints from the IG API:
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

// OpenPositionRequest is a market order that opens a position.
type OpenPositionRequest struct {
	CurrencyCode  string
	Direction     string // BUY or SELL
	Epic          string
	Expiry        string // "-" when empty, for epics without an expiry
	LimitDistance int    // points from the entry; 0 for no limit
	Size          float64
	StopDistance  int // points from the entry; 0 for no stop
}

// OpenPosition opens a position at market (POST /positions/otc, Version 2) and returns IG's
// confirmation of it. A rejected order is not an error: check DealStatus.
func (client *IGClient) OpenPosition(req OpenPositionRequest) (DealConfirmation, error) {
	expiry := req.Expiry
	if expiry == "" {
		expiry = "-"
	}
	order := openOrderPayload{
		CurrencyCode:  req.CurrencyCode,
		Direction:     req.Direction,
		Epic:          req.Epic,
		Expiry:        expiry,
		ForceOpen:     true,
		LimitDistance: req.LimitDistance,
		OrderType:     "MARKET",
		Size:          req.Size,
		StopDistance:  req.StopDistance,
	}
	var ref dealReference
	if err := client.call("POST", "/positions/otc", "2", order, &ref); err != nil {
		return DealConfirmation{}, fmt.Errorf("open position: %w", err)
	}
	return client.Confirm(ref.DealReference)
}

// closeOrderPayload maps to the IG OTC position close request (Version 1, _method: DELETE).
type closeOrderPayload struct {
	DealId      string  `json:"dealId"`
	Direction   string  `json:"direction"`
	OrderType   string  `json:"orderType"`
	Size        float64 `json:"size"`
	TimeInForce string  `json:"timeInForce"`
}

// ClosePositionRequest closes all or part of an open position at market.
type ClosePositionRequest struct {
	DealId    string
	Direction string // the opposite of the position's: SELL closes a BUY
	Size      float64
}

// ClosePosition closes a position at market and returns IG's confirmation of it. IG wants a
// POST with the _method: DELETE header, because a DELETE cannot carry a body.
func (client *IGClient) ClosePosition(req ClosePositionRequest) (DealConfirmation, error) {
	order := closeOrderPayload{
		DealId:      req.DealId,
		Direction:   req.Direction,
		OrderType:   "MARKET",
		Size:        req.Size,
		TimeInForce: "FILL_OR_KILL",
	}
	var ref dealReference
	if err := client.call("POST", "/positions/otc", "1", order, &ref, map[string]string{"_method": "DELETE"}); err != nil {
		return DealConfirmation{}, fmt.Errorf("close position: %w", err)
	}
	return client.Confirm(ref.DealReference)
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
	ContractSize         float64 `json:"contractSize"`
	ControlledRisk       bool    `json:"controlledRisk"`
	CreatedDate          string  `json:"createdDate"`
	CreatedDateUTC       string  `json:"createdDateUTC"`
	Currency             string  `json:"currency"`
	DealId               string  `json:"dealId"`
	DealReference        string  `json:"dealReference"`
	Direction            string  `json:"direction"`
	LimitLevel           float64 `json:"limitLevel"`
	LimitedRiskPremium   *int    `json:"limitedRiskPremium"`
	Level                float64 `json:"level"`
	Size                 float64 `json:"size"`
	StopLevel            float64 `json:"stopLevel"`
	TrailingStep         *int    `json:"trailingStep"`
	TrailingStopDistance *int    `json:"trailingStopDistance"`
}

type PositionResponse struct {
	Positions []struct {
		Market   Market   `json:"market"`
		Position Position `json:"position"`
	} `json:"positions"`
}

func (client *IGClient) Positions() (PositionResponse, error) {
	var pr PositionResponse
	if err := client.call("GET", "/positions", "2", nil, &pr); err != nil {
		return pr, fmt.Errorf("get positions: %w", err)
	}
	return pr, nil
}
