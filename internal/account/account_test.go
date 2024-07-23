package account_test

import (
	"os"
	"testing"

	"bitbucket.org/goig/internal/account"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
)

func TestAuthenticateThenGetAccountDetails(t *testing.T) {
	apiKey := os.Getenv("IG_API_KEY")
	password := os.Getenv("IG_PASSWORD")
	username := os.Getenv("IG_USERNAME")

	if apiKey == "" || username == "" || password == "" {
		t.Skip("environment variables are not set")
	}

	client := resty.New()
	client.SetBaseURL("https://demo-api.ig.com/gateway/deal")

	authResponse, err := account.Authenticate(client, account.AuthRequest{
		ApiKey:   apiKey,
		Password: password,
		Username: username,
	})
	assert.NoError(t, err)
	assert.NotNil(t, authResponse)
	assert.NotEmpty(t, authResponse.AccountID)
	assert.NotEmpty(t, authResponse.OAuthToken.AccessToken)

	details, err := account.GetAccountDetails(client, apiKey, authResponse)
	assert.NoError(t, err)
	assert.NotEmpty(t, details)
}
