package account

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type AuthRequest struct {
	ApiKey   string
	Password string
	Username string
}

type AuthResponse struct {
	AccountID  string `json:"accountId"`
	ClientID   string `json:"clientId"`
	OAuthToken struct {
		AccessToken  string `json:"access_token"`
		ExpiresIn    string `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
		TokenType    string `json:"token_type"`
	} `json:"oauthToken"`
}

func Authenticate(client *resty.Client, req AuthRequest) (*AuthResponse, error) {
	resp, err := client.R().
		SetHeaders(map[string]string{
			"Content-Type": "application/json",
			"Accept":       "application/json;charset=UTF-8",
			"X-IG-API-KEY": req.ApiKey,
			"Version":      "3",
		}).
		SetBody(map[string]string{
			"identifier": req.Username,
			"password":   req.Password,
		}).
		Post(client.BaseURL + "/session")

	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode(), resp.Body())
	}

	var authResponse AuthResponse
	err = json.Unmarshal(resp.Body(), &authResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return &authResponse, nil
}

func GetAccountDetails(client *resty.Client, apiKey string, authResponse *AuthResponse) (map[string]interface{}, error) {
	response, err := client.R().
		SetHeaders(map[string]string{
			"Content-Type":  "application/json",
			"Accept":        "application/json",
			"Authorization": "Bearer " + authResponse.OAuthToken.AccessToken,
			"IG-ACCOUNT-ID": authResponse.AccountID,
			"X-IG-API-KEY":  apiKey,
		}).
		Get(client.BaseURL + "/accounts")

	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}

	if response.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", response.StatusCode(), response.Body())
	}

	var accountDetails map[string]interface{}
	err = json.Unmarshal(response.Body(), &accountDetails)
	if err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return accountDetails, nil
}
