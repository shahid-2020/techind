package indicators

import (
	"errors"
	"math"
)

func ROC(prices []float64, period int) ([]float64, error) {
	if period <= 0 {
		return nil, ErrInvalidPeriod
	}
	if err := validatePrices(prices); err != nil {
		return nil, err
	}
	if err := validatePeriod(prices, period+1); err != nil {
		return nil, err
	}

	result := make([]float64, len(prices)-period)
	for i := period; i < len(prices); i++ {
		base := prices[i-period]
		if base == 0 {
			return nil, errors.New("division by zero in ROC calculation")
		}
		result[i-period] = ((prices[i] - base) / base) * 100
	}
	return result, nil
}

func CCI(highs, lows, closes []float64, period int) ([]float64, error) {
	if len(highs) != len(lows) || len(lows) != len(closes) {
		return nil, errors.New("input arrays must have same length")
	}

	if err := validatePrices(highs); err != nil {
		return nil, err
	}
	if err := validatePrices(lows); err != nil {
		return nil, err
	}
	if err := validatePrices(closes); err != nil {
		return nil, err
	}

	if err := validatePeriod(closes, period); err != nil {
		return nil, err
	}

	result := make([]float64, len(closes)-period+1)

	for i := period - 1; i < len(closes); i++ {
		sma := 0.0
		typicalPrices := make([]float64, period)
		for j := 0; j < period; j++ {
			idx := i - period + 1 + j
			typicalPrices[j] = (highs[idx] + lows[idx] + closes[idx]) / 3.0
			sma += typicalPrices[j]
		}
		sma /= float64(period)

		meanDev := 0.0
		for _, tp := range typicalPrices {
			meanDev += math.Abs(tp - sma)
		}
		meanDev /= float64(period)

		idx := i - period + 1
		if meanDev != 0 {
			result[idx] = (typicalPrices[period-1] - sma) / (0.015 * meanDev)
		} else {
			result[idx] = 0
		}
	}

	return result, nil
}
