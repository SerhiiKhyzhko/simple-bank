package util

const (
	USD = "USD"
	EUR = "EUR"
	UAH = "UAH"
)

// IsSupportedCurrency return true if the currency is supported
func IsSupportedCurrency(currency string) bool {
	switch currency {
	case UAH, USD, EUR:
		return true
	}
	return false
}
