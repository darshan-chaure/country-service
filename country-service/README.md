1. How to run:



go mod tidy

go run cmd/server/main.go



2\. How to test:



go test ./... -cover

go test ./... -race



3\. How to give API call:



curl "http://localhost:8000/api/countries/search?name=India"

