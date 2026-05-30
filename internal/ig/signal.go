package ig

import (
	"fmt"
	"math"
)

// TradeSignal is the JSON signature of the Kafka topic
type TradeSignal struct {
	Units      int      `json:"units"`
	Price      float64  `json:"price"`
	StopLoss   *float64 `json:"stopLoss"`
	TakeProfit *float64 `json:"takeProfit"`
	Action     string   `json:"action"` // BUY | SELL
	Instrument string   `json:"instrument"`
	Strategy   string   `json:"strategy"`
	Timestamp  string   `json:"timestamp"`
}

type instrumentConfig struct {
	Epic      string
	PointSize float64 // minimum price movement
	Currency  string
}

// instruments maps Oanda instrument codes and eToro stock symbols to IG epic codes
var instruments = map[string]instrumentConfig{
	// Major FX
	"EUR_USD": {"CS.D.EURUSD.MINI.IP", 0.0001, "USD"},
	"GBP_USD": {"CS.D.GBPUSD.MINI.IP", 0.0001, "USD"},
	"USD_JPY": {"CS.D.USDJPY.MINI.IP", 0.01, "JPY"},
	"USD_CHF": {"CS.D.USDCHF.MINI.IP", 0.0001, "CHF"},
	"AUD_USD": {"CS.D.AUDUSD.MINI.IP", 0.0001, "USD"},
	"USD_CAD": {"CS.D.USDCAD.MINI.IP", 0.0001, "CAD"},
	"NZD_USD": {"CS.D.NZDUSD.MINI.IP", 0.0001, "USD"},
	// Indices
	"SPX500_USD": {"IX.D.SPTRD.IFM.IP", 0.1, "USD"},
	"NAS100_USD": {"IX.D.NASDAQ.IFM.IP", 0.1, "USD"},
	"US30_USD":   {"IX.D.DOW.IFM.IP", 1.0, "USD"},
	"UK100_GBP":  {"IX.D.FTSE.IFM.IP", 0.1, "GBP"},
	"DE30_EUR":   {"IX.D.DAX.IFM.IP", 1.0, "EUR"},
	"DE40_EUR":   {"IX.D.DAX.IFM.IP", 1.0, "EUR"},
	"FR40_EUR":   {"IX.D.CAC.IFM.IP", 1.0, "EUR"},
	"JP225_USD":  {"IX.D.NIKKEI.IFM.IP", 1.0, "JPY"},
	"AU200_AUD":  {"IX.D.ASX.IFM.IP", 1.0, "AUD"},
	// Commodities
	"XAU_USD":    {"CS.D.CFDGOLD.CFM.IP", 0.1, "USD"},
	"XAG_USD":    {"CS.D.CFDSILVER.CFM.IP", 0.01, "USD"},
	"BCO_USD":    {"CC.D.LCO.UNC.IP", 0.01, "USD"},
	"WTICO_USD":  {"CC.D.CL.UNC.IP", 0.01, "USD"},
	"NATGAS_USD": {"CC.D.NG.UNC.IP", 0.001, "USD"},
	// Crypto
	"BTC_USD": {"CS.D.BITCOIN.TODAY.IP", 1.0, "USD"},
	"ETH_USD": {"CS.D.ETHUSD.TODAY.IP", 0.1, "USD"},
	// US Stocks — IG epic pattern: UA.D.<TICKER>.CASH.IP
	"AAPL":  {"UA.D.AAPL.CASH.IP", 0.01, "USD"},
	"TSLA":  {"UA.D.TSLA.CASH.IP", 0.01, "USD"},
	"MSFT":  {"UA.D.MSFT.CASH.IP", 0.01, "USD"},
	"AMZN":  {"UA.D.AMZN.CASH.IP", 0.01, "USD"},
	"GOOGL": {"UA.D.GOOGL.CASH.IP", 0.01, "USD"},
	"NVDA":  {"UA.D.NVDA.CASH.IP", 0.01, "USD"},
	"META":  {"UA.D.META.CASH.IP", 0.01, "USD"},
	"NFLX":  {"UA.D.NFLX.CASH.IP", 0.01, "USD"},
}

// ExecuteSignal translates a TradeSignal from Kafka into an IG market order.
// Stop and limit distances are derived by dividing the absolute price difference by the instrument's
// point size, matching IG's required integer-points format.
func (c *IGClient) ExecuteSignal(sig TradeSignal) (string, error) {
	cfg, ok := instruments[sig.Instrument]
	if !ok {
		return "", fmt.Errorf("no IG epic mapping for instrument %q. Add it to instruments map in signal.go", sig.Instrument)
	}

	if err := c.EnsureAuthenticated(); err != nil {
		return "", err
	}

	order := openOrderPayload{
		CurrencyCode:   cfg.Currency,
		Direction:      sig.Action,
		Epic:           cfg.Epic,
		Expiry:         "-",
		ForceOpen:      sig.StopLoss != nil || sig.TakeProfit != nil,
		GuaranteedStop: false,
		OrderType:      "MARKET",
		Size:           math.Abs(float64(sig.Units)),
	}

	if sig.StopLoss != nil {
		order.StopDistance = int(math.Round(math.Abs(sig.Price-*sig.StopLoss) / cfg.PointSize))
	}
	if sig.TakeProfit != nil {
		order.LimitDistance = int(math.Round(math.Abs(*sig.TakeProfit-sig.Price) / cfg.PointSize))
	}

	resp, err := c.do("POST", "/positions/otc", "2", order)
	if err != nil {
		return "", fmt.Errorf("signal order request failed: %w", err)
	}
	if resp.IsError() {
		return "", fmt.Errorf("signal order rejected (%d): %s", resp.StatusCode(), resp.String())
	}

	return resp.String(), nil
}
