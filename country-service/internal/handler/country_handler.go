package handler

import (
	"encoding/json"
	"net/http"

	"country-service/internal/service"
)

type CountryHandler struct {
	service *service.CountryService
}

func NewHandler(s *service.CountryService) *CountryHandler {
	return &CountryHandler{service: s}
}

func (h *CountryHandler) SearchCountry(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	country, err := h.service.GetCountry(ctx, name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(country)
}