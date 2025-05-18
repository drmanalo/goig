package ig_test

import (
	"testing"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
	"lekat.uk/goig/internal/ig"
)

func TestTradingView(t *testing.T) {
	r := require.New(t)

	order := ig.TradingViewOrderRequest{
		Currency:  "USD",
		Direction: "SELL",
		Epic:      "CS.D.EURUSD.MINI.IP",
		Size:      1.0,
	}

	client := &ig.IGClient{Client: resty.New()}

	// test placing an order
	deal, err := client.PlaceOrder(order)
	r.NoError(err)
	r.Contains(deal, "dealReference")
	t.Logf("order placed: %s", deal)

	// it takes 45 seconds to place a tradeable position
	time.Sleep(1 * time.Minute)

	// test retrieving orders
	pos, err := client.Positions()
	r.NoError(err)

	var dealId string
	for _, p := range pos.Positions {
		if p.Market.Epic == order.Epic && p.Position.Direction == order.Direction {
			dealId = p.Position.DealId
			break
		}
	}
	t.Logf("found dealId: %s", dealId)
	r.NotEmpty(dealId)
}

func TestCloseOrder(t *testing.T) {
	r := require.New(t)

	order := ig.TradingViewOrderRequest{
		DealId:    "DIAAAATULSTG3BB",
		Direction: "SELL",
		Size:      1.0,
	}

	client := &ig.IGClient{Client: resty.New()}

	// test closing an order
	deal, err := client.CloseOrder(order)
	r.NoError(err)
	r.Contains(deal, "dealReference")
	t.Logf("order closed: %s", deal)
}
