package ig_test

import (
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
	"lekat.uk/goig/internal/ig"
)

func TestPlaceOrder(t *testing.T) {
	r := require.New(t)

	order := ig.PlaceOrderRequest{
		Currency:  "USD",
		Direction: "SELL",
		Epic:      "CS.D.AUDUSD.MINI.IP",
		Size:      1.0,
	}

	client := &ig.IGClient{Client: resty.New()}
	deal, err := client.PlaceOrder(order)
	r.NoError(err)
	r.Contains(deal, "dealReference")
}

func TestCloseOrder(t *testing.T) {
	r := require.New(t)

	order := ig.CloseOrderRequest{
		Currency:  "USD",
		DealID:    "XMMLEF6ZAE8TYP5",
		Direction: "BUY",
		Size:      1.0,
	}

	client := &ig.IGClient{Client: resty.New()}
	deal, err := client.CloseOrder(order)
	r.NoError(err)
	r.Contains(deal, "dealReference")
}
