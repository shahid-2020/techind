package indicators

import "errors"

var (
	ErrInsufficientData = errors.New("insufficient data for calculation")
	ErrInvalidPeriod    = errors.New("period must be positive")
	ErrNegativePrice    = errors.New("price cannot be negative")
)

func validatePeriod(data []float64, period int) error {
	if period <= 0 {
		return ErrInvalidPeriod
	}
	if len(data) < period {
		return ErrInsufficientData
	}
	return nil
}

func validatePrices(prices []float64) error {
	for _, p := range prices {
		if p < 0 {
			return ErrNegativePrice
		}
	}
	return nil
}

func priceChanges(prices []float64) []float64 {
	if prices == nil || len(prices) <= 1 {
		return []float64{}
	}

	changes := make([]float64, len(prices)-1)
	for i := 1; i < len(prices); i++ {
		changes[i-1] = prices[i] - prices[i-1]
	}
	return changes
}
