package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetCountry_Success(t *testing.T) {
	// Mock REST Countries API
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/name/India", r.URL.Path)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"name": {"common": "India"},
				"capital": ["New Delhi"],
				"population": 1380004385,
				"currencies": {
					"INR": {"symbol": "₹"}
				}
			}
		]`))
	}))
	defer server.Close()

	client := NewClient(server.Client())
	client.baseURL = server.URL

	result, err := client.GetCountry(context.Background(), "India")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "India", result.Name)
	assert.Equal(t, "New Delhi", result.Capital)
	assert.Equal(t, "₹", result.Currency)
	assert.Equal(t, int64(1380004385), result.Population)
}

func TestGetCountry_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.Client())
	client.baseURL = server.URL

	result, err := client.GetCountry(context.Background(), "India")

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestGetCountry_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`invalid-json`))
	}))
	defer server.Close()

	client := NewClient(server.Client())
	client.baseURL = server.URL

	result, err := client.GetCountry(context.Background(), "India")

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestGetCountry_EmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[]`))
	}))
	defer server.Close()

	client := NewClient(server.Client())
	client.baseURL = server.URL

	result, err := client.GetCountry(context.Background(), "India")

	assert.Error(t, err)
	assert.Nil(t, result)
}