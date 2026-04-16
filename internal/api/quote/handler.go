package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tomimartin01/lambda-http-api/internal/core"
)

type Handler struct {
	srv *core.QuoteService
}

func NewHandler(srv *core.QuoteService) Handler {
	return Handler{
		srv: srv,
	}
}

func (h Handler) CreateQuoteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return

	}

	var req CreateQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			writeResponse(w, http.StatusBadRequest, "invalid type for field: "+typeErr.Field)
			return
		}
		return
	}

	quoteCreate := core.QuoteCreation{
		Age:           req.Age,
		ProductType:   core.ProductType(req.ProductType),
		InsuredAmount: req.InsuredAmount,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.srv.Calculate(r.Context(), quoteCreate))
}

func (h Handler) ValidateQuoteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeValidationResponse(w, http.StatusMethodNotAllowed, false, "method not allowed")
		return
	}

	var req CreateQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			writeValidationResponse(w, http.StatusBadRequest, false, "invalid type for field: "+typeErr.Field)
			return
		}
		writeValidationResponse(w, http.StatusBadRequest, false, err.Error())
		return
	}

	quote := core.QuoteCreation{
		Age:           req.Age,
		ProductType:   core.ProductType(req.ProductType),
		InsuredAmount: req.InsuredAmount,
	}

	isValid, err := h.srv.Validate(r.Context(), quote)
	if err != nil {
		writeValidationResponse(w, http.StatusBadRequest, false, err.Error())
		return
	}

	writeValidationResponse(w, http.StatusOK, isValid, "")
}
