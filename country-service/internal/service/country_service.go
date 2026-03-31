package service

import (
	"context"
	"log"

	"country-service/internal/cache"
	"country-service/internal/client"
	"country-service/internal/model"
)

type CountryService struct {
	cache  cache.Cache
	client *client.RestClient
}

func NewCountryService(c cache.Cache, cl *client.RestClient) *CountryService {
	return &CountryService{
		cache:  c,
		client: cl,
	}
}

func (s *CountryService) GetCountry(ctx context.Context, name string) (*model.Country, error) {
	if val, ok := s.cache.Get(name); ok {
		log.Println("cache hit")
		return val.(*model.Country), nil
	}

	log.Println("cache miss")

	country, err := s.client.GetCountry(ctx, name)
	if err != nil {
		return nil, err
	}

	s.cache.Set(name, country)
	return country, nil
}