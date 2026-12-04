package straddle

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"lekat.uk/goig/internal/ig"
)

type fakeIG struct{ created []ig.WorkingOrderRequest }

func (f *fakeIG) Market(string) (ig.MarketDetails, error) {
	var m ig.MarketDetails
	m.Instrument.Expiry = "-"
	m.Instrument.Currencies = append(m.Instrument.Currencies, struct {
		Code string `json:"code"`
	}{Code: "USD"})
	return m, nil
}

func (f *fakeIG) CreateWorkingOrder(r ig.WorkingOrderRequest) (ig.DealConfirmation, error) {
	f.created = append(f.created, r)
	return ig.DealConfirmation{DealStatus: "ACCEPTED", DealId: "D1"}, nil
}

func placer(dryRun bool, now int64) (*Placer, *fakeIG) {
	f := &fakeIG{}
	cfg := Config{DryRun: dryRun, Size: 2.5,
		Epics: map[string]Epic{"GBPUSD": {"CS.D.GBPUSD.MINI.IP", 10000}}}
	return NewPlacer(cfg, f, func() time.Time { return time.UnixMilli(now) }), f
}

func TestPlaceSendsTwoStopOrdersGoodTillExpire(t *testing.T) {
	p, f := placer(false, 1000)
	a := alert(t)
	require.NoError(t, p.Place(a))
	require.Len(t, f.created, 2)
	assert.Equal(t, ig.WorkingOrderRequest{
		CurrencyCode: "USD", DealReference: "STRDL20261203L", Direction: "BUY", Epic: "CS.D.GBPUSD.MINI.IP",
		Expiry: "-", ForceOpen: true, GoodTillDate: ig.GoodTillDate(a.Expire), Level: 13022.5,
		LimitLevel: 13061.5, Size: 2.5, StopLevel: 12990, TimeInForce: "GOOD_TILL_DATE", Type: "STOP",
	}, f.created[0])
	assert.Equal(t, "SELL", f.created[1].Direction)
	assert.Equal(t, 12990.0, f.created[1].Level)
}

func TestDryRunSendsNothing(t *testing.T) {
	p, f := placer(true, 1000)
	require.NoError(t, p.Place(alert(t)))
	assert.Empty(t, f.created)
}

func TestExpiredAlertPlacesNothing(t *testing.T) {
	p, f := placer(false, 2_000_000_000_001)
	require.NoError(t, p.Place(alert(t)))
	assert.Empty(t, f.created)
}

func TestUnknownSymbolIsAnError(t *testing.T) {
	p, f := placer(false, 1000)
	a := alert(t)
	a.Symbol = "EURUSD"
	assert.ErrorContains(t, p.Place(a), "no IG epic")
	assert.Empty(t, f.created)
}
