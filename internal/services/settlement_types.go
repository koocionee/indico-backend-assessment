package services

type AggregateResult struct {
	MerchantID int
	Date       string
	Gross      int64
	Fee        int64
	Net        int64
	Count      int
}
