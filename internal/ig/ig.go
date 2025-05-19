package ig

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
)

const DEAL_ENDPOINT = "https://demo-api.ig.com/gateway/deal"

type AuthResponse struct {
	AccountId  string `json:"accountId"`
	ClientId   string `json:"clientId"`
	OAuthToken struct {
		AccessToken  string `json:"access_token"`
		ExpiresIn    string `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
		TokenType    string `json:"token_type"`
	} `json:"oauthToken"`
}

type IGClient struct {
	Client       *resty.Client
	AccessToken  string
	AccountId    string
	RefreshToken string
	TokenExpiry  time.Time
}

func (ig *IGClient) Authenticate() error {
	var auth AuthResponse

	res, err := ig.Client.R().
		SetHeaders(map[string]string{
			"Accept":       "application/json; charset=UTF-8",
			"Content-Type": "application/json; charset=UTF-8",
			"X-IG-API-KEY": GetAPIKey(),
			"Version":      "3",
		}).
		SetBody(map[string]string{
			"identifier": os.Getenv("IG_USERNAME"),
			"password":   os.Getenv("IG_PASSWORD"),
		}).
		SetResult(&auth).
		Post(DEAL_ENDPOINT + "/session")

	if err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}
	if res.StatusCode() >= 400 {
		return fmt.Errorf("auth failed: %s", res.String())
	}

	expiresAt, err := strconv.Atoi(auth.OAuthToken.ExpiresIn)
	if err != nil {
		return fmt.Errorf("token expiration is not a number: %w", err)
	}

	ig.AccountId = auth.AccountId
	ig.AccessToken = auth.OAuthToken.AccessToken
	ig.RefreshToken = auth.OAuthToken.RefreshToken
	ig.TokenExpiry = time.Now().Add(time.Duration(expiresAt) * time.Second)

	return nil
}

func (ig *IGClient) EnsureAuthenticated() error {
	if ig.AccessToken == "" || time.Now().After(ig.TokenExpiry) {
		return ig.Authenticate()
	}
	return nil
}

func GetAPIKey() string {
	return os.Getenv("IG_API_KEY")
}
