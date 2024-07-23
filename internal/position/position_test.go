package position_test

import (
	"os"
	"testing"

	"bitbucket.org/goig/internal/account"
	"bitbucket.org/goig/internal/position"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
)

func TestGamble(t *testing.T) {
	apiKey := os.Getenv("IG_API_KEY")
	password := os.Getenv("IG_PASSWORD")
	username := os.Getenv("IG_USERNAME")

	if apiKey == "" || username == "" || password == "" {
		t.Skip("environment variables are not set")
	}

	client := resty.New()
	client.SetBaseURL("https://demo-api.ig.com/gateway/deal")

	// authenticate first
	authResponse, err := account.Authenticate(client, account.AuthRequest{
		ApiKey:   apiKey,
		Password: password,
		Username: username,
	})
	assert.NoError(t, err)
	assert.NotNil(t, authResponse)

	order := position.OrderRequest{
		AccountID:      authResponse.AccountID,
		ApiKey:         apiKey,
		AuthToken:      authResponse.OAuthToken.AccessToken,
		CurrencyCode:   "USD",
		Direction:      "SELL",
		Epic:           "CS.D.AUDUSD.MINI.IP",
		Expiry:         "-",
		ForceOpen:      true,
		GuaranteedStop: false,
		LimitDistance:  20,
		StopDistance:   20,
		OrderType:      "MARKET",
		Size:           1.0,
	}

	err = position.Gamble(client, order)
	assert.NoError(t, err)
}
