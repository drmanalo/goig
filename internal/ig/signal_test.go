package ig

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

// newMockServer starts a test HTTP server that satisfies IG auth and order requests.
// If captured is non-nil the order payload sent by the client is decoded into it.
func newMockServer(t *testing.T, captured *openOrderPayload) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/session":
			var auth AuthResponse
			auth.AccountId = "TESTACCT"
			auth.OAuthToken.AccessToken = "test-token"
			auth.OAuthToken.ExpiresIn = "3600"
			auth.OAuthToken.RefreshToken = "test-refresh"
			json.NewEncoder(w).Encode(auth)
		case "/positions/otc":
			if captured != nil {
				json.NewDecoder(r.Body).Decode(captured)
			}
			json.NewEncoder(w).Encode(map[string]string{"dealReference": "TESTREF001"})
		default:
			http.Error(w, "unexpected path: "+r.URL.Path, http.StatusNotFound)
		}
	}))
}

func TestExecuteSignal_UnknownInstrument(t *testing.T) {
	c := New()
	_, err := c.ExecuteSignal(TradeSignal{Instrument: "UNKNOWN_XYZ"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "UNKNOWN_XYZ")
}

func TestExecuteSignal_OrderPayload(t *testing.T) {
	tests := []struct {
		name          string
		sig           TradeSignal
		wantEpic      string
		wantCurrency  string
		wantStop      int
		wantLimit     int
		wantForceOpen bool
	}{
		{
			name: "EUR_USD BUY with SL and TP",
			sig: TradeSignal{
				Instrument: "EUR_USD",
				Action:     "BUY",
				Units:      1,
				Price:      1.0800,
				StopLoss:   ptr(1.0750), // 50 pips → 50 points
				TakeProfit: ptr(1.0900), // 100 pips → 100 points
			},
			wantEpic:      "CS.D.EURUSD.MINI.IP",
			wantCurrency:  "USD",
			wantStop:      50,
			wantLimit:     100,
			wantForceOpen: true,
		},
		{
			name: "USD_JPY SELL with SL above entry",
			sig: TradeSignal{
				Instrument: "USD_JPY",
				Action:     "SELL",
				Units:      1,
				Price:      150.00,
				StopLoss:   ptr(150.50), // 0.50 / 0.01 = 50 points
			},
			wantEpic:      "CS.D.USDJPY.MINI.IP",
			wantCurrency:  "JPY",
			wantStop:      50,
			wantLimit:     0,
			wantForceOpen: true,
		},
		{
			name: "XAU_USD BUY no SL or TP",
			sig: TradeSignal{
				Instrument: "XAU_USD",
				Action:     "BUY",
				Units:      1,
				Price:      2000.0,
			},
			wantEpic:      "CS.D.CFDGOLD.CFM.IP",
			wantCurrency:  "USD",
			wantStop:      0,
			wantLimit:     0,
			wantForceOpen: false,
		},
		{
			name: "SPX500_USD with SL and TP",
			sig: TradeSignal{
				Instrument: "SPX500_USD",
				Action:     "BUY",
				Units:      1,
				Price:      5000.0,
				StopLoss:   ptr(4950.0), // 50 / 0.1 = 500 points
				TakeProfit: ptr(5100.0), // 100 / 0.1 = 1000 points
			},
			wantEpic:      "IX.D.SPTRD.IFM.IP",
			wantCurrency:  "USD",
			wantStop:      500,
			wantLimit:     1000,
			wantForceOpen: true,
		},
		{
			name: "AAPL stock BUY",
			sig: TradeSignal{
				Instrument: "AAPL",
				Action:     "BUY",
				Units:      10,
				Price:      180.00,
				StopLoss:   ptr(175.00), // 5.00 / 0.01 = 500 points
				TakeProfit: ptr(190.00), // 10.00 / 0.01 = 1000 points
			},
			wantEpic:      "UA.D.AAPL.CASH.IP",
			wantCurrency:  "USD",
			wantStop:      500,
			wantLimit:     1000,
			wantForceOpen: true,
		},
		{
			name: "BTC_USD with TP only",
			sig: TradeSignal{
				Instrument: "BTC_USD",
				Action:     "BUY",
				Units:      1,
				Price:      50000.0,
				TakeProfit: ptr(53000.0), // 3000 / 1.0 = 3000 points
			},
			wantEpic:      "CS.D.BITCOIN.TODAY.IP",
			wantCurrency:  "USD",
			wantStop:      0,
			wantLimit:     3000,
			wantForceOpen: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var captured openOrderPayload
			ts := newMockServer(t, &captured)
			defer ts.Close()

			c := New()
			c.client.SetBaseURL(ts.URL)

			result, err := c.ExecuteSignal(tt.sig)
			require.NoError(t, err)
			assert.Contains(t, result, "dealReference")

			assert.Equal(t, tt.wantEpic, captured.Epic)
			assert.Equal(t, tt.sig.Action, captured.Direction)
			assert.Equal(t, tt.wantCurrency, captured.CurrencyCode)
			assert.Equal(t, tt.wantStop, captured.StopDistance)
			assert.Equal(t, tt.wantLimit, captured.LimitDistance)
			assert.Equal(t, tt.wantForceOpen, captured.ForceOpen)
			assert.Equal(t, math.Abs(float64(tt.sig.Units)), captured.Size)
			assert.Equal(t, "MARKET", captured.OrderType)
			assert.Equal(t, "-", captured.Expiry)
		})
	}
}

func TestExecuteSignal_ReusesTokenWithoutReauth(t *testing.T) {
	authCalls := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/session" {
			authCalls++
			var auth AuthResponse
			auth.AccountId = "TESTACCT"
			auth.OAuthToken.AccessToken = "test-token"
			auth.OAuthToken.ExpiresIn = "3600"
			auth.OAuthToken.RefreshToken = "test-refresh"
			json.NewEncoder(w).Encode(auth)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"dealReference": "REF"})
	}))
	defer ts.Close()

	c := New()
	c.client.SetBaseURL(ts.URL)

	sig := TradeSignal{Instrument: "EUR_USD", Action: "BUY", Units: 1, Price: 1.08}
	_, err := c.ExecuteSignal(sig)
	require.NoError(t, err)
	_, err = c.ExecuteSignal(sig)
	require.NoError(t, err)

	assert.Equal(t, 1, authCalls, "should authenticate once and reuse the token")
}
