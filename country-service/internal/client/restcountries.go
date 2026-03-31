package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"country-service/internal/model"
)

type RestClient struct {
	baseURL string
	client  *http.Client
}

func NewClient() *RestClient {
	return &RestClient{
		baseURL: "https://restcountries.com/v3.1",
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

type apiResponse []struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	Capital    []string `json:"capital"`
	Population int64    `json:"population"`
	Currencies map[string]struct {
		Symbol string `json:"symbol"`
	} `json:"currencies"`
}

func (r *RestClient) GetCountry(ctx context.Context, name string) (*model.Country, error) {
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/name/%s", r.baseURL, name), nil)
	if err != nil {
		return nil, err
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed API call: %d", resp.StatusCode)
	}

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, err
	}

	if len(apiResp) == 0 {
		return nil, fmt.Errorf("country not found")
	}

	c := apiResp[0]

	var currencySymbol string
	for _, v := range c.Currencies {
		currencySymbol = v.Symbol
		break
	}

	capital := ""
	if len(c.Capital) > 0 {
		capital = c.Capital[0]
	}

	return &model.Country{
		Name:       c.Name.Common,
		Capital:    capital,
		Currency:   currencySymbol,
		Population: c.Population,
	}, nil
}