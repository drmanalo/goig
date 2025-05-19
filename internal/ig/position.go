package ig

import (
	"fmt"
)

// Position request structure
//
//	If a limitDistance is set, then forceOpen must be true
//	If a limitLevel is set, then forceOpen must be true
//	If a stopDistance is set, then forceOpen must be true
//	If a stopLevel is set, then forceOpen must be true
//	If guaranteedStop equals true, then set only one of stopLevel,stopDistance
//	If orderType equals LIMIT, then DO NOT set quoteId
//	If orderType equals LIMIT, then set level
//	If orderType equals MARKET, then DO NOT set level,quoteId
//	If orderType equals QUOTE, then set level,quoteId
//	If trailingStop equals false, then DO NOT set trailingStopIncrement
//	If trailingStop equals true, then DO NOT set stopLevel
//	If trailingStop equals true, then guaranteedStop must be false
//	If trailingStop equals true, then set stopDistance,trailingStopIncrement
//	Set only one of {limitLevel,limitDistance}
//	Set only one of {stopLevel,stopDistance}
type IGOrder struct {
	AccountId             string  `json:"accountId"`
	ApiKey                string  `json:"apiKey"`
	AuthToken             string  `json:"authToken"`
	CurrencyCode          string  `json:"currencyCode"`
	DealId                string  `json:"dealId,omitempty"`
	DealReference         string  `json:"dealReference,omitempty"`
	Direction             string  `json:"direction"`
	Epic                  string  `json:"epic,omitempty"`
	Expiry                string  `json:"expiry,omitempty"`
	ForceOpen             bool    `json:"forceOpen,omitempty"`
	GuaranteedStop        bool    `json:"guaranteedStop"`
	Level                 int     `json:"level,omitempty"`
	LimitDistance         int     `json:"limitDistance,omitempty"`
	LimitLevel            int     `json:"limitLevel,omitempty"`
	OrderType             string  `json:"orderType"`
	QuoteId               string  `json:"quoteId,omitempty"`
	Size                  float32 `json:"size"`
	StopDistance          int     `json:"stopDistance,omitempty"`
	StopLevel             int     `json:"stopLevel,omitempty"`
	TimeInForce           string  `json:"timeInForce,omitempty"`
	TrailingStop          bool    `json:"trailingStop,omitempty"`
	TrailingStopIncrement int     `json:"trailingStopIncrement,omitempty"`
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
	}
}

type TradingViewOrderRequest struct {
	Action        string  `json:"action"` // "open" or "close"
	Currency      string  `json:"currency"`
	DealId        string  `json:"dealId"`
	Direction     string  `json:"direction"` // "BUY" or "SELL"
	Epic          string  `json:"epic"`      // e.g. "CS.D.AUDUSD.MINI.IP"
	LimitDistance int     `json:"limitDistance"`
	OrderType     string  `json:"orderType"` // "MARKET"
	Size          float32 `json:"size"`      // size to close
	StopDistance  int     `json:"stopDistance"`
	TimeInForce   string  `json:"timeInForce"` // usually "FILL_OR_KILL"
}

func (ig *IGClient) CloseOrder(tor TradingViewOrderRequest) (string, error) {
	if err := ig.EnsureAuthenticated(); err != nil {
		return "", fmt.Errorf("authentication failed: %w", err)
	}

	order := IGOrder{
		DealId:      tor.DealId,
		Direction:   tor.Direction, // opposite of open position
		OrderType:   "MARKET",
		Size:        tor.Size,
		TimeInForce: "FILL_OR_KILL",
	}

	resp, err := ig.Client.R().
		SetHeaders(map[string]string{
			"Accept":        "application/json",
			"Authorization": "Bearer " + ig.AccessToken,
			"Content-Type":  "application/json",
			"IG-ACCOUNT-ID": ig.AccountId,
			"X-IG-API-KEY":  GetAPIKey(),
			"Version":       "1",
			"_method":       "DELETE",
		}).
		SetBody(order).
		Post(DEAL_ENDPOINT + "/positions/otc")

	if err != nil {
		return "", fmt.Errorf("close order failed: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return "", fmt.Errorf("close order rejected: %s", resp.String())
	}

	return resp.String(), nil
}

func (ig *IGClient) PlaceOrder(tor TradingViewOrderRequest) (string, error) {
	if err := ig.EnsureAuthenticated(); err != nil {
		return "", err
	}

	order := IGOrder{
		CurrencyCode:   tor.Currency,
		Direction:      tor.Direction,
		Epic:           tor.Epic,
		Expiry:         "-",
		ForceOpen:      true,
		GuaranteedStop: false,
		OrderType:      "MARKET",
		Size:           tor.Size,
		LimitDistance:  20,
		StopDistance:   20,
	}

	resp, err := ig.Client.R().
		SetHeaders(map[string]string{
			"Accept":        "application/json",
			"Authorization": "Bearer " + ig.AccessToken,
			"Content-Type":  "application/json",
			"IG-ACCOUNT-ID": ig.AccountId,
			"X-IG-API-KEY":  GetAPIKey(),
			"Version":       "2",
		}).
		SetBody(order).
		Post(DEAL_ENDPOINT + "/positions/otc")

	if err != nil {
		return "", fmt.Errorf("place order failed: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return "", fmt.Errorf("place order rejected: %s", resp.String())
	}

	return resp.String(), nil
}

func (ig *IGClient) Positions() (PositionResponse, error) {
	var pr PositionResponse

	if err := ig.EnsureAuthenticated(); err != nil {
		return pr, fmt.Errorf("authentication failed: %w", err)
	}

	resp, err := ig.Client.R().
		SetHeaders(map[string]string{
			"Accept":        "application/json",
			"Authorization": "Bearer " + ig.AccessToken,
			"Content-Type":  "application/json",
			"IG-ACCOUNT-ID": ig.AccountId,
			"X-IG-API-KEY":  GetAPIKey(),
			"Version":       "2",
		}).
		SetResult(&pr).
		Get(DEAL_ENDPOINT + "/positions")

	if err != nil {
		return pr, fmt.Errorf("get positions failed: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return pr, fmt.Errorf("get positions rejected: %s", resp.String())
	}

	return pr, nil
}
