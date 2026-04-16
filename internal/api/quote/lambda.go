package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/aws/aws-lambda-go/events"

	"github.com/tomimartin01/lambda-http-api/internal/core"
)

type LambdaHandler struct {
	srv *core.QuoteService
}

func NewLambdaHandler(srv *core.QuoteService) *LambdaHandler {
	return &LambdaHandler{srv: srv}
}

func (h *LambdaHandler) CreateQuote(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var dto CreateQuoteRequest
	if err := json.Unmarshal([]byte(req.Body), &dto); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return WriteResponseLambdaError(http.StatusBadRequest, "invalid type for field: "+typeErr.Field)
		}
		return WriteResponseLambdaError(http.StatusBadRequest, err.Error())
	}

	quote := core.QuoteCreation{
		Age:           dto.Age,
		ProductType:   core.ProductType(dto.ProductType),
		InsuredAmount: dto.InsuredAmount,
	}

	result := h.srv.Calculate(ctx, quote)

	return writeResponseLambdaOK(result)
}

func (h *LambdaHandler) ValidateQuote(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var dto CreateQuoteRequest
	if err := json.Unmarshal([]byte(req.Body), &dto); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return WriteResponseLambdaError(http.StatusBadRequest, "invalid type for field: "+typeErr.Field)
		}
		return WriteResponseLambdaError(http.StatusBadRequest, err.Error())
	}

	quote := core.QuoteCreation{
		Age:           dto.Age,
		ProductType:   core.ProductType(dto.ProductType),
		InsuredAmount: dto.InsuredAmount,
	}

	isValid, err := h.srv.Validate(ctx, quote)
	if err != nil {
		return WriteResponseLambdaError(http.StatusBadRequest, err.Error())
	}

	return writeResponseLambdaOK(ValidateResponse{Valid: isValid})
}

func (h *LambdaHandler) HealthHandler(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return writeResponseLambdaOK(map[string]string{"message": "OK!"})
}
