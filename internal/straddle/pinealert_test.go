package straddle

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const secret = "s3cret-s3cret-s3cret"

const openJSON = `{"secret":"s3cret-s3cret-s3cret","action":"open","day":"20261203","symbol":"gbpusd",
	"oco":false,"expire":2000000000000,"close_at":2000000036000,
	"long":{"entry":1.30225,"sl":1.299,"tp":1.30615},
	"short":{"entry":1.299,"sl":1.30225,"tp":1.2951}}`

func TestParseOpen(t *testing.T) {
	a, err := ParseAlert([]byte(openJSON), secret)
	require.NoError(t, err)
	assert.Equal(t, &PineAlert{Action: "open", Day: "20261203", Symbol: "GBPUSD", Expire: 2_000_000_000_000,
		Long: Leg{1.30225, 1.299, 1.30615}, Short: Leg{1.299, 1.30225, 1.2951}}, a)
}

func TestParseRefusals(t *testing.T) {
	for _, tc := range []struct{ name, from, to, want string }{
		{"wrong secret", secret, "nope", "bad secret"},
		{"bad day", `"20261203"`, `"2026-12-3"`, "yyyyMMdd"},
		{"no expire", `"expire":2000000000000`, `"expire":0`, "expire"},
		{"long levels swapped", `"long":{"entry":1.30225,"sl":1.299`, `"long":{"entry":1.299,"sl":1.30225`, "long needs"},
		{"short levels swapped", `"tp":1.2951`, `"tp":1.31`, "short needs"},
		{"not JSON", openJSON, "hello", "not a valid alert"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseAlert([]byte(strings.Replace(openJSON, tc.from, tc.to, 1)), secret)
			assert.ErrorContains(t, err, tc.want)
		})
	}
}

func TestOtherActionsNeedOnlyTheSecret(t *testing.T) {
	a, err := ParseAlert([]byte(`{"secret":"s3cret-s3cret-s3cret","action":"close"}`), secret)
	require.NoError(t, err)
	assert.Equal(t, "close", a.Action)
}
