package position

import (
	"encoding/json"
	"fmt"

	"github.com/go-resty/resty/v2"
)

// Position reqquest structure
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
type OrderRequest struct {
	AccountID             string `json:"accountId"`
	ApiKey                string `json:"apiKey"`
	AuthToken             string `json:"authToken"`
	CurrencyCode          string `json:"currencyCode"`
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

func Gamble(client *resty.Client, order OrderRequest) error {
	jsonOrder, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("failed to marshal order request: %v", err)
	}

	resp, err := client.R().
		SetHeaders(map[string]string{
			"Content-Type":  "application/json",
			"Accept":        "application/json",
			"Authorization": "Bearer " + order.AuthToken,
			"IG-ACCOUNT-ID": order.AccountID,
			"X-IG-API-KEY":  order.ApiKey,
			"Version":       "2",
		}).
		SetBody(jsonOrder).
		Post(client.BaseURL + "/positions/otc")

	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}

	if resp.StatusCode() != 200 && resp.StatusCode() != 201 {
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode(), resp.Body())
	}

	return nil
}
