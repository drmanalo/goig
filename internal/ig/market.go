package ig

import (
	"fmt"
	"net/url"
)

// MarketDetails is the part of IG's market details reply (GET /markets/{epic}, Version 3)
// needed to place working orders.
type MarketDetails struct {
	Instrument struct {
		Expiry     string `json:"expiry"`
		Currencies []struct {
			Code string `json:"code"`
		} `json:"currencies"`
	} `json:"instrument"`
	Snapshot struct {
		Bid float64 `json:"bid"`
	} `json:"snapshot"`
}

// Market fetches the instrument and current bid of one epic.
func (c *IGClient) Market(epic string) (MarketDetails, error) {
	var m MarketDetails
	if err := c.call("GET", "/markets/"+url.PathEscape(epic), "3", nil, &m); err != nil {
		return m, fmt.Errorf("market %s: %w", epic, err)
	}
	return m, nil
}
