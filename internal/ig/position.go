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
	AccountID             string `json:"accountId"`
	ApiKey                string `json:"apiKey"`
	AuthToken             string `json:"authToken"`
	CurrencyCode          string `json:"currencyCode"`
	DealID                string `json:"dealId,omitempty"`
	DealReference         string `json:"dealReference,omitempty"`
	Direction             string `json:"direction"`
	Epic                  string `json:"epic"`
	Expiry                string `json:"expiry"`
	ForceOpen             bool   `json:"forceOpen"`
	GuaranteedStop        bool   `json:"guaranteedStop"`
	Level                 int    `json:"level,omitempty"`
	LimitDistance         int    `json:"limitDistance,omitempty"`
	LimitLevel            int    `json:"limitLevel,omitempty"`
	OrderType             string `json:"orderType"`
	QuoteID               string `json:"quoteId,omitempty"`
	Size                  int    `json:"size"`
	StopDistance          int    `json:"stopDistance,omitempty"`
	StopLevel             int    `json:"stopLevel,omitempty"`
	TimeInForce           string `json:"timeInForce,omitempty"`
	TrailingStop          bool   `json:"trailingStop,omitempty"`
	TrailingStopIncrement int    `json:"trailingStopIncrement,omitempty"`
}

type CloseOrderRequest struct {
	Currency       string `json:"currency"`
	DealID         string `json:"dealId"`
	Direction      string `json:"direction"`      // "BUY" or "SELL"
	GuaranteedStop bool   `json:"guaranteedStop"` // usually false
	OrderType      string `json:"orderType"`      // "MARKET"
	Size           int    `json:"size"`           // size to close
	TimeInForce    string `json:"timeInForce"`    // usually "FILL_OR_KILL"
}

type PlaceOrderRequest struct {
	Currency  string `json:"currency"`
	Direction string `json:"direction"` // "BUY" or "SELL"
	Epic      string `json:"epic"`      // e.g. "CS.D.AUDUSD.MINI.IP"
	Size      int    `json:"size"`      // position size
}

func (ig *IGClient) CloseOrder(cor CloseOrderRequest) (string, error) {
	if err := ig.EnsureAuthenticated(); err != nil {
		return "", fmt.Errorf("authentication failed: %w", err)
	}

	order := IGOrder{
		CurrencyCode: cor.Currency,
		DealID:       cor.DealID,
		Direction:    cor.Direction, // opposite of open position
		OrderType:    "MARKET",
		Size:         cor.Size,
		TimeInForce:  "FILL_OR_KILL",
	}

	resp, err := ig.Client.R().
		SetHeaders(map[string]string{
			"Accept":        "application/json",
			"Authorization": "Bearer " + ig.AccessToken,
			"Content-Type":  "application/json",
			"IG-ACCOUNT-ID": ig.AccountID,
			"X-IG-API-KEY":  GetAPIKey(),
			"Version":       "1",
		}).
		SetBody(order).
		Delete(DEAL_ENDPOINT + "/positions/otc")

	if err != nil {
		return "", fmt.Errorf("close order failed: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return "", fmt.Errorf("close order rejected: %s", resp.String())
	}

	return resp.String(), nil
}

func (ig *IGClient) PlaceOrder(por PlaceOrderRequest) (string, error) {
	if err := ig.EnsureAuthenticated(); err != nil {
		return "", err
	}

	order := IGOrder{
		CurrencyCode:   por.Currency,
		Direction:      por.Direction,
		Epic:           por.Epic,
		Expiry:         "-",
		ForceOpen:      true,
		GuaranteedStop: false,
		OrderType:      "MARKET",
		Size:           por.Size,
		LimitDistance:  20,
		StopDistance:   20,
	}

	resp, err := ig.Client.R().
		SetHeaders(map[string]string{
			"Accept":        "application/json",
			"Authorization": "Bearer " + ig.AccessToken,
			"Content-Type":  "application/json",
			"IG-ACCOUNT-ID": ig.AccountID,
			"X-IG-API-KEY":  GetAPIKey(),
			"Version":       "2",
		}).
		SetBody(order).
		Post(DEAL_ENDPOINT + "/positions/otc")

	if err != nil {
		return "", fmt.Errorf("failed to place order: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return "", fmt.Errorf("order rejected: %s", resp.String())
	}

	return resp.String(), nil
}
