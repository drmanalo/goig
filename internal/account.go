package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-resty/resty/v2"
)

const (
	baseURL = "https://demo-api.ig.com/gateway/deal"
)

var (
	apiKey   = os.Getenv("IG_API_KEY")
	password = os.Getenv("IG_PASSWORD")
	username = os.Getenv("IG_USERNAME")
)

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

func main() {
	client := resty.New()
	authResponse, err := authenticate(client)
	if err != nil {
		log.Fatalf("error authenticating: %v", err)
	}

	accountDetails, err := getAccountDetails(client, authResponse)
	if err != nil {
		log.Fatalf("error getting account details: %v", err)
	}

	fmt.Printf("Account Details: %+v\n", accountDetails)
}

func authenticate(client *resty.Client) (*AuthResponse, error) {
	response, err := client.R().
		SetHeaders(map[string]string{
			"Content-Type": "application/json",
			"Accept":       "application/json;charset=UTF-8",
			"X-IG-API-KEY": apiKey,
			"Version":      "3",
		}).
		SetBody(map[string]string{
			"identifier": username,
			"password":   password,
		}).
		Post(baseURL + "/session")

	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}

	if response.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", response.StatusCode(), response.Body())
	}

	var authResponse AuthResponse
	err = json.Unmarshal(response.Body(), &authResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return &authResponse, nil
}

func getAccountDetails(client *resty.Client, authResponse *AuthResponse) (map[string]interface{}, error) {
	response, err := client.R().
		SetHeaders(map[string]string{
			"Content-Type":  "application/json",
			"Accept":        "application/json",
			"Authorization": "Bearer " + authResponse.OAuthToken.AccessToken,
			"IG-ACCOUNT-ID": authResponse.AccountID,
			"X-IG-API-KEY":  apiKey,
		}).
		Get(baseURL + "/accounts")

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
