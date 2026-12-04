package main

import (
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"lekat.uk/goig/internal/ig"
	"lekat.uk/goig/internal/straddle"
)

const secret = "s3cret-s3cret-s3cret"

type fakePlacer struct {
	mu  sync.Mutex
	got []*straddle.PineAlert
}

func (f *fakePlacer) Place(a *straddle.PineAlert) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.got = append(f.got, a)
	return nil
}

// fakeBroker records what POST /tradingview asks of IG and answers with reply or err.
type fakeBroker struct {
	opened []ig.OpenPositionRequest
	closed []ig.ClosePositionRequest
	reply  ig.DealConfirmation
	err    error
}

func (f *fakeBroker) OpenPosition(r ig.OpenPositionRequest) (ig.DealConfirmation, error) {
	f.opened = append(f.opened, r)
	return f.reply, f.err
}

func (f *fakeBroker) ClosePosition(r ig.ClosePositionRequest) (ig.DealConfirmation, error) {
	f.closed = append(f.closed, r)
	return f.reply, f.err
}

func (f *fakeBroker) Positions() (ig.PositionResponse, error) {
	var pr ig.PositionResponse
	return pr, f.err
}

func body(action, sec string) string {
	return `{"secret":"` + sec + `","action":"` + action + `","day":"20261203","symbol":"GBPUSD",` +
		`"expire":2000000000000,"long":{"entry":1.30225,"sl":1.299,"tp":1.30615},` +
		`"short":{"entry":1.299,"sl":1.30225,"tp":1.2951}}`
}

func TestStraddleRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := straddle.Config{Secret: secret, AllowedIPs: []string{"52.89.214.238"}, ClientIPHeader: "X-Real-Ip"}
	for _, tc := range []struct {
		name, client, body, reply string
		want                      int
	}{
		{"open is accepted", "52.89.214.238", body("open", secret), "accepted", 200},
		{"close is ignored", "52.89.214.238", body("close", secret), "ignored", 200},
		{"unknown caller", "9.9.9.9", body("open", secret), "forbidden", 403},
		{"no client header", "", body("open", secret), "forbidden", 403},
		{"wrong secret", "52.89.214.238", body("open", "wrong"), "bad secret", 401},
		{"not JSON", "52.89.214.238", "hello", "not a valid alert", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/straddle", strings.NewReader(tc.body))
			if tc.client != "" {
				r.Header.Set("X-Real-Ip", tc.client)
			}
			newRouter(cfg, &fakePlacer{}, &fakeBroker{}).ServeHTTP(w, r)
			assert.Equal(t, tc.want, w.Code)
			assert.Contains(t, w.Body.String(), tc.reply)
		})
	}
}

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	newRouter(straddle.Config{DryRun: true}, &fakePlacer{}, &fakeBroker{}).ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	assert.JSONEq(t, `{"dry_run":true}`, w.Body.String())
}

func TestAnyoneWithTheSecretWhenNoAllowList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	newRouter(straddle.Config{Secret: secret}, &fakePlacer{}, &fakeBroker{}).
		ServeHTTP(w, httptest.NewRequest("POST", "/straddle", strings.NewReader(body("open", secret))))
	assert.Equal(t, 200, w.Code)
}

// post sends body to POST /tradingview from an allowed caller.
func post(cfg straddle.Config, b broker, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/tradingview", strings.NewReader(body))
	r.Header.Set("X-Real-Ip", "52.89.214.238")
	newRouter(cfg, &fakePlacer{}, b).ServeHTTP(w, r)
	return w
}

var live = straddle.Config{Secret: secret, AllowedIPs: []string{"52.89.214.238"}, ClientIPHeader: "X-Real-Ip"}

func TestOpenPosition(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := &fakeBroker{reply: ig.DealConfirmation{DealStatus: "ACCEPTED", DealId: "DI1"}}
	w := post(live, b, `{"secret":"`+secret+`","action":"open","epic":"CS.D.GBPUSD.MINI.IP","direction":"buy",`+
		`"size":1.5,"stopDistance":20,"limitDistance":40,"orderType":"MARKET"}`)
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), `"dealId":"DI1"`)
	require.Len(t, b.opened, 1)
	assert.Equal(t, ig.OpenPositionRequest{CurrencyCode: "GBP", Direction: "BUY", Epic: "CS.D.GBPUSD.MINI.IP",
		Size: 1.5, StopDistance: 20, LimitDistance: 40}, b.opened[0])
}

func TestClosePosition(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := &fakeBroker{reply: ig.DealConfirmation{DealStatus: "ACCEPTED", DealId: "DI1"}}
	w := post(live, b, `{"secret":"`+secret+`","action":"close","dealId":"DI1","direction":"SELL","size":1.5}`)
	assert.Equal(t, 200, w.Code)
	assert.Equal(t, []ig.ClosePositionRequest{{DealId: "DI1", Direction: "SELL", Size: 1.5}}, b.closed)
}

func TestListPositions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := post(live, &fakeBroker{}, `{"secret":"`+secret+`","action":"positions"}`)
	assert.Equal(t, 200, w.Code)
	assert.JSONEq(t, `{"positions":null}`, w.Body.String())
}

func TestPositionDryRunSendsNothing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := live
	cfg.DryRun = true
	b := &fakeBroker{}
	w := post(cfg, b, `{"secret":"`+secret+`","action":"open","epic":"E","direction":"BUY","size":1}`)
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), `"dry_run":true`)
	assert.Empty(t, b.opened)
}

func TestPositionIGVerdicts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	open := `{"secret":"` + secret + `","action":"open","epic":"E","direction":"BUY","size":1}`

	w := post(live, &fakeBroker{reply: ig.DealConfirmation{DealStatus: "REJECTED", Reason: "MARKET_CLOSED"}}, open)
	assert.Equal(t, 422, w.Code)
	assert.Contains(t, w.Body.String(), "MARKET_CLOSED")

	w = post(live, &fakeBroker{err: errors.New("IG rejected (500)")}, open)
	assert.Equal(t, 502, w.Code)
}

func TestPositionRefused(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		body, reply string
		want        int
	}{
		{`{"secret":"wrong","action":"positions"}`, "bad secret", 401},
		{`hello`, "not a valid request", 400},
		{`{"secret":"` + secret + `","action":"buy"}`, "unknown action", 400},
		{`{"secret":"` + secret + `","action":"open","direction":"BUY","size":1}`, "needs an epic", 400},
		{`{"secret":"` + secret + `","action":"open","epic":"E","direction":"LONG","size":1}`, "BUY or SELL", 400},
		{`{"secret":"` + secret + `","action":"open","epic":"E","direction":"BUY"}`, "size must be positive", 400},
		{`{"secret":"` + secret + `","action":"open","epic":"E","direction":"BUY","size":1,"stopDistance":-5}`, "negative", 400},
		{`{"secret":"` + secret + `","action":"close","direction":"SELL","size":1}`, "needs a dealId", 400},
		{`{"secret":"` + secret + `","action":"close","dealId":"D","size":1}`, "BUY or SELL", 400},
	} {
		b := &fakeBroker{}
		w := post(live, b, tc.body)
		assert.Equal(t, tc.want, w.Code, tc.body)
		assert.Contains(t, w.Body.String(), tc.reply, tc.body)
		assert.Empty(t, b.opened)
		assert.Empty(t, b.closed)
	}
}

func TestPositionUnknownCaller(t *testing.T) {
	gin.SetMode(gin.TestMode)
	b := &fakeBroker{}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/tradingview", strings.NewReader(`{"secret":"`+secret+`","action":"positions"}`))
	r.Header.Set("X-Real-Ip", "9.9.9.9")
	newRouter(live, &fakePlacer{}, b).ServeHTTP(w, r)
	assert.Equal(t, 403, w.Code)
}
