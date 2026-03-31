req := httptest.NewRequest("GET", "/api/countries/search?name=India", nil)
w := httptest.NewRecorder()

handler.SearchCountry(w, req)

assert.Equal(t, 200, w.Code)