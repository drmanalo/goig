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
