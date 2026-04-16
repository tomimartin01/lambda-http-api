package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

var (
	ErrDecodingProductType   = errors.New("json: cannot unmarshal number into Go struct field CreateQuoteRequest.productType of type string")
	ErrDecodingInsuredAmount = errors.New("json: cannot unmarshal string into Go struct field CreateQuoteRequest.insuredAmount of type float64")
	ErrDecodingAge           = errors.New("json: cannot unmarshal string into Go struct field CreateQuoteRequest.age of type int")
)

func writeValidationResponse(w http.ResponseWriter, code int, isValid bool, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ValidateResponse{Valid: isValid, Message: message})
}

func writeResponse(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ValidateResponse{Message: message})
}

func writeResponseLambdaOK(body any) (events.APIGatewayV2HTTPResponse, error) {
	b, _ := json.Marshal(body)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(b),
	}, nil
}

func WriteResponseLambdaError(code int, message string) (events.APIGatewayV2HTTPResponse, error) {
	b, _ := json.Marshal(ErrorResponse{Code: code, Message: message})
	return events.APIGatewayV2HTTPResponse{
		StatusCode: code,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(b),
	}, nil
}
