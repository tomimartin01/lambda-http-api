package core

type ProductType string

const (
	ProductAuto ProductType = "auto"
	ProductHome ProductType = "home"
)

type Quote struct {
	AgeSurcharge     float64 `json:"ageSurcharge"`
	ProductSurcharge float64 `json:"productSurcharge"`
	BasePremium      float64 `json:"basePremium"`
	FinalPremium     float64 `json:"finalPremium"`
}

type QuoteCreation struct {
	Age           int
	ProductType   ProductType
	InsuredAmount float64
}
