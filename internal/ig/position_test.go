package ig

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenPositionSendsAMarketOrderAndConfirms(t *testing.T) {
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{
		"POST /positions/otc": map[string]string{"dealReference": "REF1"},
		"GET /confirms/REF1":  map[string]any{"dealStatus": "ACCEPTED", "dealId": "DI1", "reason": "SUCCESS"},
	})
	r, err := c.OpenPosition(OpenPositionRequest{
		CurrencyCode: "GBP", Direction: "BUY", Epic: "CS.D.GBPUSD.MINI.IP", Size: 1.5, StopDistance: 20, LimitDistance: 40,
	})
	require.NoError(t, err)
	assert.Equal(t, "ACCEPTED", r.DealStatus)
	assert.Equal(t, "DI1", r.DealId)

	require.Len(t, reqs, 2)
	assert.Equal(t, "2", reqs[0].version)
	assert.Empty(t, reqs[0].override)
	assert.Equal(t, map[string]any{
		"currencyCode": "GBP", "direction": "BUY", "epic": "CS.D.GBPUSD.MINI.IP", "expiry": "-",
		"forceOpen": true, "guaranteedStop": false, "limitDistance": 40.0, "orderType": "MARKET",
		"size": 1.5, "stopDistance": 20.0,
	}, reqs[0].body)
}

func TestOpenPositionWithoutStopOrLimitLeavesThemOut(t *testing.T) {
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{
		"POST /positions/otc": map[string]string{"dealReference": "REF2"},
		"GET /confirms/REF2":  map[string]any{"dealStatus": "ACCEPTED"},
	})
	_, err := c.OpenPosition(OpenPositionRequest{CurrencyCode: "GBP", Direction: "SELL", Epic: "E", Expiry: "DEC-26", Size: 1})
	require.NoError(t, err)
	assert.NotContains(t, reqs[0].body, "stopDistance")
	assert.NotContains(t, reqs[0].body, "limitDistance")
	assert.Equal(t, "DEC-26", reqs[0].body["expiry"])
}

func TestClosePositionPostsWithMethodDelete(t *testing.T) {
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{
		"POST /positions/otc": map[string]string{"dealReference": "REF3"},
		"GET /confirms/REF3":  map[string]any{"dealStatus": "ACCEPTED", "dealId": "DI1"},
	})
	r, err := c.ClosePosition(ClosePositionRequest{DealId: "DI1", Direction: "SELL", Size: 1.5})
	require.NoError(t, err)
	assert.Equal(t, "ACCEPTED", r.DealStatus)

	require.Len(t, reqs, 2)
	assert.Equal(t, "POST", reqs[0].method)
	assert.Equal(t, "DELETE", reqs[0].override)
	assert.Equal(t, "1", reqs[0].version)
	assert.Equal(t, map[string]any{
		"dealId": "DI1", "direction": "SELL", "orderType": "MARKET", "size": 1.5, "timeInForce": "FILL_OR_KILL",
	}, reqs[0].body)
}

func TestOpenPositionReportsIGErrors(t *testing.T) {
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{}) // every route 404s
	_, err := c.OpenPosition(OpenPositionRequest{Direction: "BUY", Epic: "E", Size: 1})
	assert.ErrorContains(t, err, "open position")
}
