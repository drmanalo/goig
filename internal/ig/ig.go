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
	client       *resty.Client
	AccessToken  string
	AccountId    string
	RefreshToken string
	TokenExpiry  time.Time
}

func New() *IGClient {
	return &IGClient{
		client: resty.New().
			SetBaseURL(DEAL_ENDPOINT).
			SetHeader("Accept", "application/json").
			SetHeader("Content-Type", "application/json"),
	}
}

func (c *IGClient) Authenticate() error {
	var auth AuthResponse

	resp, err := c.client.R().
		SetHeader("Accept", "application/json; charset=UTF-8").
		SetHeader("Content-Type", "application/json; charset=UTF-8").
		SetHeader("X-IG-API-KEY", os.Getenv("IG_API_KEY")).
		SetHeader("Version", "3").
		SetBody(map[string]string{
			"identifier": os.Getenv("IG_USERNAME"),
			"password":   os.Getenv("IG_PASSWORD"),
		}).
		SetResult(&auth).
		Post("/session")

	if err != nil {
		return fmt.Errorf("auth request failed: %w", err)
	}
	if resp.IsError() {
		return fmt.Errorf("auth rejected (%d): %s", resp.StatusCode(), resp.String())
	}

	expiresIn, err := strconv.Atoi(auth.OAuthToken.ExpiresIn)
	if err != nil {
		return fmt.Errorf("parse token expiry: %w", err)
	}

	c.AccountId = auth.AccountId
	c.AccessToken = auth.OAuthToken.AccessToken
	c.RefreshToken = auth.OAuthToken.RefreshToken
	c.TokenExpiry = time.Now().Add(time.Duration(expiresIn) * time.Second)

	return nil
}

func (c *IGClient) EnsureAuthenticated() error {
	if c.AccessToken == "" || time.Now().After(c.TokenExpiry) {
		return c.Authenticate()
	}
	return nil
}

// do sends an authenticated request to the IG API.
// extraHeaders is optional and overrides per-request headers.
func (c *IGClient) do(method, path, version string, payload any, extraHeaders ...map[string]string) (*resty.Response, error) {
	r := c.client.R().
		SetHeader("Authorization", "Bearer "+c.AccessToken).
		SetHeader("IG-ACCOUNT-ID", c.AccountId).
		SetHeader("X-IG-API-KEY", os.Getenv("IG_API_KEY")).
		SetHeader("Version", version)

	if payload != nil {
		r = r.SetBody(payload)
	}

	for _, extra := range extraHeaders {
		r = r.SetHeaders(extra)
	}

	return r.Execute(method, path)
}
