package api

type CreateQuoteRequest struct {
	Age           int     `json:"age"`
	ProductType   string  `json:"productType"`
	InsuredAmount float64 `json:"insuredAmount"`
}

type CreateQuoteResponse struct {
	QuoteID string  `json:"quoteId"`
	Premium float64 `json:"premium"`
	Status  string  `json:"status"`
}

type ValidateResponse struct {
	Valid   bool   `json:"valid,omitempty"`
	Message string `json:"message,omitempty"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
