package core

import "errors"

var (
	ErrMissingAge           = errors.New("missing field: age")
	ErrMissingInsuredAmount = errors.New("missing field: insuredAmount")
	ErrInvalidProductType   = errors.New("invalid product type")
)
