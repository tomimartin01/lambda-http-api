package main

import (
	"log"
	"net/http"

	api "github.com/tomimartin01/lambda-http-api/internal/api/quote"
	"github.com/tomimartin01/lambda-http-api/internal/core"
)

func main() {
	service := &core.QuoteService{}

	handlers := api.NewHandler(service)

	http.HandleFunc("/quote", handlers.CreateQuoteHandler)
	http.HandleFunc("/quote/validate", handlers.ValidateQuoteHandler)

	log.Println("Running on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
