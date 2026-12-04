package ig

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

const DEAL_ENDPOINT = "https://demo-api.ig.com/gateway/deal"

const TOKEN_DELAY = 5 * time.Second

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
	mu           sync.Mutex // guards the session fields below; HTTP handlers share one client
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
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.authenticate()
}

func (c *IGClient) authenticate() error {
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
	if account := os.Getenv("IG_ACC_NUMBER"); account != "" {
		c.AccountId = account
	}
	c.AccessToken = auth.OAuthToken.AccessToken
	c.RefreshToken = auth.OAuthToken.RefreshToken
	c.TokenExpiry = time.Now().Add(time.Duration(expiresIn) * time.Second)

	return nil
}

func (c *IGClient) EnsureAuthenticated() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Renew a few seconds early so a token never expires mid-request.
	if c.AccessToken == "" || time.Now().Add(TOKEN_DELAY).After(c.TokenExpiry) {
		return c.authenticate()
	}
	return nil
}

// do sends an authenticated request to the IG API.
// extraHeaders is optional and overrides per-request headers.
func (c *IGClient) do(method, path, version string, payload any, extraHeaders ...map[string]string) (*resty.Response, error) {
	c.mu.Lock()
	token, account := c.AccessToken, c.AccountId
	c.mu.Unlock()
	r := c.client.R().
		SetHeader("Authorization", "Bearer "+token).
		SetHeader("IG-ACCOUNT-ID", account).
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

// call sends an authenticated request, logging in again once if IG answers 401,
// and decodes a successful JSON reply into out when out is not nil.
func (c *IGClient) call(method, path, version string, payload, out any, extraHeaders ...map[string]string) error {
	if err := c.EnsureAuthenticated(); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}
	resp, err := c.do(method, path, version, payload, extraHeaders...)
	if err == nil && resp.StatusCode() == http.StatusUnauthorized {
		if err := c.Authenticate(); err != nil {
			return fmt.Errorf("authentication failed: %w", err)
		}
		resp, err = c.do(method, path, version, payload, extraHeaders...)
	}
	if err != nil {
		return fmt.Errorf("%s %s request failed: %w", method, path, err)
	}
	if resp.IsError() {
		return &APIError{Status: resp.StatusCode(), Body: resp.String()}
	}
	if out != nil {
		if err := json.Unmarshal(resp.Body(), out); err != nil {
			return fmt.Errorf("decode %s response: %w", path, err)
		}
	}
	return nil
}

// APIError is an IG reply with an HTTP error status.
type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string { return fmt.Sprintf("IG rejected (%d): %s", e.Status, e.Body) }
