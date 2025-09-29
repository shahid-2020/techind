package indicators

import (
	"errors"
)

func RSI(prices []float64, period int) ([]float64, error) {
	if period <= 0 {
		return nil, ErrInvalidPeriod
	}
	if err := validatePrices(prices); err != nil {
		return nil, err
	}
	if err := validatePeriod(prices, period+1); err != nil {
		return nil, err
	}

	changes := priceChanges(prices)
	gains := make([]float64, len(changes))
	losses := make([]float64, len(changes))

	for i, change := range changes {
		if change > 0 {
			gains[i] = change
		} else {
			losses[i] = -change
		}
	}

	result := make([]float64, len(prices)-period)

	avgGain := 0.0
	avgLoss := 0.0
	for i := 0; i < period; i++ {
		avgGain += gains[i]
		avgLoss += losses[i]
	}
	avgGain /= float64(period)
	avgLoss /= float64(period)

	if avgLoss == 0 {
		result[0] = 100.0
	} else {
		rs := avgGain / avgLoss
		result[0] = 100.0 - (100.0 / (1.0 + rs))
	}

	for i := period; i < len(gains); i++ {
		avgGain = (avgGain*(float64(period-1)) + gains[i]) / float64(period)
		avgLoss = (avgLoss*(float64(period-1)) + losses[i]) / float64(period)

		if avgLoss == 0 {
			result[i-period+1] = 100.0
		} else {
			rs := avgGain / avgLoss
			result[i-period+1] = 100.0 - (100.0 / (1.0 + rs))
		}
	}

	return result, nil
}

func Stochastic(highs, lows, closes []float64, period int) ([]float64, []float64, error) {
	if len(highs) != len(lows) || len(lows) != len(closes) {
		return nil, nil, errors.New("input arrays must have same length")
	}
	if err := validatePrices(highs); err != nil {
		return nil, nil, err
	}
	if err := validatePrices(lows); err != nil {
		return nil, nil, err
	}
	if err := validatePrices(closes); err != nil {
		return nil, nil, err
	}
	if err := validatePeriod(closes, period); err != nil {
		return nil, nil, err
	}

	kValues := make([]float64, len(closes)-period+1)
	dValues := make([]float64, len(closes)-period+1)

	for i := period - 1; i < len(closes); i++ {
		highestHigh := highs[i]
		lowestLow := lows[i]
		for j := i - period + 1; j <= i; j++ {
			if highs[j] > highestHigh {
				highestHigh = highs[j]
			}
			if lows[j] < lowestLow {
				lowestLow = lows[j]
			}
		}
		if highestHigh != lowestLow {
			kValues[i-period+1] = ((closes[i] - lowestLow) / (highestHigh - lowestLow)) * 100
		} else {
			kValues[i-period+1] = 50.0
		}
	}

	for i := 2; i < len(kValues); i++ {
		dValues[i] = (kValues[i-2] + kValues[i-1] + kValues[i]) / 3.0
	}

	if len(kValues) < 3 {
		return kValues, []float64{}, nil
	}
	return kValues, dValues[2:], nil
}

func WilliamsR(highs, lows, closes []float64, period int) ([]float64, error) {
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
		highestHigh := highs[i]
		lowestLow := lows[i]
		for j := i - period + 1; j <= i; j++ {
			if highs[j] > highestHigh {
				highestHigh = highs[j]
			}
			if lows[j] < lowestLow {
				lowestLow = lows[j]
			}
		}
		if highestHigh != lowestLow {
			result[i-period+1] = ((highestHigh - closes[i]) / (highestHigh - lowestLow)) * -100
		} else {
			result[i-period+1] = -50.0
		}
	}

	return result, nil
}
