package straddle

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"lekat.uk/goig/internal/ig"
)

type IG interface {
	Market(epic string) (ig.MarketDetails, error)
	CreateWorkingOrder(ig.WorkingOrderRequest) (ig.DealConfirmation, error)
}

// Placer places the morning straddle orders on IG.
type Placer struct {
	cfg Config
	ig  IG
	now func() time.Time
	mu  sync.Mutex // one alert at a time
}

func NewPlacer(cfg Config, client IG, now func() time.Time) *Placer {
	return &Placer{cfg: cfg, ig: client, now: now}
}

// Place puts the buy stop and the sell stop on IG, each good till the alert's expire time.
func (p *Placer) Place(a *PineAlert) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if a.Expire <= p.now().UnixMilli() {
		slog.Info("alert already expired, nothing placed", "day", a.Day)
		return nil
	}
	epic, ok := p.cfg.Epics[a.Symbol]
	if !ok {
		return fmt.Errorf("no IG epic configured for %s", a.Symbol)
	}
	// IG wants the order's currency and expiry, which only the market details carry.
	m, err := p.ig.Market(epic.Epic)
	if err != nil {
		return err
	}
	currency := "GBP"
	if len(m.Instrument.Currencies) > 0 && m.Instrument.Currencies[0].Code != "" {
		currency = m.Instrument.Currencies[0].Code
	}
	expiry := m.Instrument.Expiry
	if expiry == "" {
		expiry = "-"
	}
	till := ig.GoodTillDate(a.Expire)
	// IG's bid next to the levels shows at a glance whether the epic's multiplier is right.
	slog.Info("market", "epic", epic.Epic, "ig_bid", m.Snapshot.Bid, "factor", epic.Factor)

	for _, o := range Straddle(a, epic.Factor) {
		desc := fmt.Sprintf("%s %s STOP %g/pt %s @ %g stop %g limit %g till %s",
			a.Day, o.Side, p.cfg.Size, epic.Epic, o.Level, o.StopLevel, o.LimitLevel, till)
		if p.cfg.DryRun {
			slog.Info("[DRY RUN] would place " + desc)
			continue
		}
		r, err := p.ig.CreateWorkingOrder(ig.WorkingOrderRequest{
			CurrencyCode: currency, DealReference: o.Reference, Direction: o.Side, Epic: epic.Epic,
			Expiry: expiry, ForceOpen: true, Level: o.Level, LimitLevel: o.LimitLevel,
			Size: p.cfg.Size, StopLevel: o.StopLevel, Type: "STOP",
			TimeInForce: "GOOD_TILL_DATE", GoodTillDate: till,
		})
		switch {
		case err != nil:
			slog.Error("failed "+desc, "err", err)
		case r.DealStatus == "ACCEPTED":
			slog.Info("placed "+desc, "dealId", r.DealId)
		default:
			slog.Error("rejected "+desc, "reason", r.Reason)
		}
	}
	return nil
}
