package ig

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type seen struct {
	method, path, version, override, account string
	body                                     map[string]any
}

// failOnce answers a request with status once, then with then.
type failOnce struct {
	status int
	then   any
}

// igServer fakes the IG endpoints the straddle uses and records every request after login.
func igServer(t *testing.T, reqs *[]seen, routes map[string]any) *IGClient {
	t.Helper()
	logins := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/session" {
			logins++
			var auth AuthResponse
			auth.AccountId = "DEFAULT"
			auth.OAuthToken.AccessToken = "token" + string(rune('0'+logins))
			auth.OAuthToken.ExpiresIn = "60"
			json.NewEncoder(w).Encode(auth)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		s := seen{r.Method, r.URL.Path, r.Header.Get("Version"), r.Header.Get("_method"), r.Header.Get("IG-ACCOUNT-ID"), nil}
		json.Unmarshal(raw, &s.body)
		*reqs = append(*reqs, s)
		reply, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			http.Error(w, `{"errorCode":"unexpected"}`, http.StatusNotFound)
			return
		}
		if f, isFail := reply.(failOnce); isFail {
			w.WriteHeader(f.status)
			w.Write([]byte(`{"errorCode":"error.security.oauth-token-invalid"}`))
			routes[r.Method+" "+r.URL.Path] = f.then
			return
		}
		json.NewEncoder(w).Encode(reply)
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.client.SetBaseURL(ts.URL)
	return c
}

func TestCreateWorkingOrderSendsTheOrderAndConfirms(t *testing.T) {
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{
		"POST /workingorders/otc":      map[string]string{"dealReference": "STRDL20261203L"},
		"GET /confirms/STRDL20261203L": map[string]any{"dealStatus": "ACCEPTED", "dealId": "DIAAAA1", "reason": "SUCCESS"},
	})
	r, err := c.CreateWorkingOrder(WorkingOrderRequest{
		CurrencyCode: "USD", DealReference: "STRDL20261203L", Direction: "BUY", Epic: "CS.D.GBPUSD.MINI.IP",
		Expiry: "-", ForceOpen: true, GoodTillDate: GoodTillDate(1796292000000), Level: 1.30225,
		LimitLevel: 1.30615, Size: 3.07, StopLevel: 1.299, TimeInForce: "GOOD_TILL_DATE", Type: "STOP",
	})
	require.NoError(t, err)
	assert.Equal(t, "ACCEPTED", r.DealStatus)
	assert.Equal(t, "DIAAAA1", r.DealId)

	require.Len(t, reqs, 2)
	assert.Equal(t, "2", reqs[0].version)
	assert.Equal(t, map[string]any{
		"currencyCode": "USD", "dealReference": "STRDL20261203L", "direction": "BUY",
		"epic": "CS.D.GBPUSD.MINI.IP", "expiry": "-", "forceOpen": true, "goodTillDate": "2026/12/03 10:00:00",
		"guaranteedStop": false, "level": 1.30225, "limitLevel": 1.30615, "size": 3.07, "stopLevel": 1.299,
		"timeInForce": "GOOD_TILL_DATE", "type": "STOP",
	}, reqs[0].body)
	assert.Equal(t, "GET", reqs[1].method)
	assert.Equal(t, "1", reqs[1].version)
}

func TestRejectedWorkingOrderIsNotAnError(t *testing.T) {
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{
		"POST /workingorders/otc": map[string]string{"dealReference": "R1"},
		"GET /confirms/R1":        map[string]any{"dealStatus": "REJECTED", "reason": "LEVEL_TOLERANCE_EXCEEDED"},
	})
	r, err := c.CreateWorkingOrder(WorkingOrderRequest{Direction: "BUY", Type: "STOP"})
	require.NoError(t, err)
	assert.Equal(t, "REJECTED", r.DealStatus)
	assert.Equal(t, "LEVEL_TOLERANCE_EXCEEDED", r.Reason)
}

func TestMarketDetails(t *testing.T) {
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{
		"GET /markets/CS.D.GBPUSD.MINI.IP": map[string]any{
			"instrument":   map[string]any{"name": "GBP/USD Mini", "expiry": "-", "currencies": []any{map[string]any{"code": "USD"}}},
			"dealingRules": map[string]any{"minDealSize": map[string]any{"unit": "POINTS", "value": 0.5}, "minNormalStopOrLimitDistance": map[string]any{"unit": "POINTS", "value": 2}},
			"snapshot":     map[string]any{"marketStatus": "TRADEABLE", "bid": 1.301, "offer": 1.3011, "scalingFactor": 10000},
		},
	})
	m, err := c.Market("CS.D.GBPUSD.MINI.IP")
	require.NoError(t, err)
	assert.Equal(t, "3", reqs[0].version)
	assert.Equal(t, "-", m.Instrument.Expiry)
	assert.Equal(t, "USD", m.Instrument.Currencies[0].Code)
	assert.Equal(t, 1.301, m.Snapshot.Bid)
}

func TestConfirmRetriesWhileIGHasNotRecordedTheDeal(t *testing.T) {
	confirmWait = time.Millisecond
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{
		"GET /confirms/LATE": failOnce{http.StatusNotFound, map[string]any{"dealStatus": "ACCEPTED", "dealId": "D1"}},
	})
	r, err := c.Confirm("LATE")
	require.NoError(t, err)
	assert.Equal(t, "D1", r.DealId)
	assert.Len(t, reqs, 2)

	reqs = nil
	_, err = c.Confirm("MISSING")
	require.Error(t, err)
	assert.Len(t, reqs, 5) // gives up after five 404s
}

func TestExpiredTokenLogsInAgainOnce(t *testing.T) {
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{
		"GET /markets/E": failOnce{http.StatusUnauthorized, map[string]any{}},
	})
	_, err := c.Market("E")
	require.NoError(t, err)
	assert.Len(t, reqs, 2, "one retry after logging in again")
	assert.Equal(t, "token2", c.AccessToken)
}

func TestAccountNumberOverridesTheLoginDefault(t *testing.T) {
	t.Setenv("IG_ACC_NUMBER", "Z9")
	var reqs []seen
	c := igServer(t, &reqs, map[string]any{"GET /markets/E": map[string]any{}})
	_, err := c.Market("E")
	require.NoError(t, err)
	assert.Equal(t, "Z9", reqs[0].account)
}
