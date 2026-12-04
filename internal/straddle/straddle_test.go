package straddle

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func alert(t *testing.T) *PineAlert {
	a, err := ParseAlert([]byte(openJSON), secret)
	require.NoError(t, err)
	return a
}

func TestOrdersInPriceUnits(t *testing.T) {
	assert.Equal(t, []WorkingOrder{
		{"BUY", 1.30225, 1.299, 1.30615, "STRDL20261203L"},
		{"SELL", 1.299, 1.30225, 1.2951, "STRDL20261203S"},
	}, Straddle(alert(t), 1))
}

func TestOrdersInPoints(t *testing.T) {
	assert.Equal(t, []WorkingOrder{
		{"BUY", 13022.5, 12990, 13061.5, "STRDL20261203L"},
		{"SELL", 12990, 13022.5, 12951, "STRDL20261203S"},
	}, Straddle(alert(t), 10000))
}

func TestOrdersInHundredths(t *testing.T) {
	assert.Equal(t, []WorkingOrder{
		{"BUY", 130.225, 129.9, 130.615, "STRDL20261203L"},
		{"SELL", 129.9, 130.225, 129.51, "STRDL20261203S"},
	}, Straddle(alert(t), 100))
}
