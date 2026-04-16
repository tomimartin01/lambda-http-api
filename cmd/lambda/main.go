package main

import (
	"context"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	api "github.com/tomimartin01/lambda-http-api/internal/api/quote"
	"github.com/tomimartin01/lambda-http-api/internal/core"
)

func main() {
	service := &core.QuoteService{}
	h := api.NewLambdaHandler(service)

	lambda.Start(func(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		switch req.RawPath {
		case "/quote":
			if req.RequestContext.HTTP.Method != http.MethodPost {
				return api.WriteResponseLambdaError(http.StatusMethodNotAllowed, "method not allowed")
			}
			return h.CreateQuote(ctx, req)
		case "/quote/validate":
			if req.RequestContext.HTTP.Method != http.MethodPost {
				return api.WriteResponseLambdaError(http.StatusMethodNotAllowed, "method not allowed")
			}
			return h.ValidateQuote(ctx, req)
		case "/":
			if req.RequestContext.HTTP.Method != http.MethodGet {
				return api.WriteResponseLambdaError(http.StatusMethodNotAllowed, "method not allowed")
			}
			return h.HealthHandler(ctx, req)
		default:
			return api.WriteResponseLambdaError(http.StatusNotFound, "method not found")
		}
	})
}
