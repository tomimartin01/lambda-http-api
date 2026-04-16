package core

import "context"

type QuoteService struct{}

func (s *QuoteService) Calculate(ctx context.Context, q QuoteCreation) Quote {
	basePremium := q.InsuredAmount * 0.05

	ageSurcharge := 0.0
	if q.Age > 60 {
		ageSurcharge = basePremium * 0.15
	} else if q.Age < 25 {
		ageSurcharge = basePremium * 0.2
	}

	productSurcharge := 0.0
	if q.ProductType == ProductHome {
		productSurcharge = q.InsuredAmount * 0.05
	}

	return Quote{
		BasePremium:      basePremium,
		AgeSurcharge:     ageSurcharge,
		ProductSurcharge: productSurcharge,
		FinalPremium:     basePremium + ageSurcharge + productSurcharge,
	}
}

func (s *QuoteService) Validate(ctx context.Context, q QuoteCreation) (bool, error) {
	if q.Age == 0 {
		return false, ErrMissingAge
	}
	if q.InsuredAmount == 0 {
		return false, ErrMissingInsuredAmount
	}
	if q.ProductType != ProductAuto && q.ProductType != ProductHome {
		return false, ErrInvalidProductType
	}
	return true, nil
}
