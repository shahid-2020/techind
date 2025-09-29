package indicators

import (
	"errors"
	"math"
)

func BollingerBands(prices []float64, period int, multiplier float64) ([]float64, []float64, []float64, error) {
	if err := validatePrices(prices); err != nil {
		return nil, nil, nil, err
	}
	if err := validatePeriod(prices, period); err != nil {
		return nil, nil, nil, err
	}

	middleBand := make([]float64, len(prices)-period+1)
	upperBand := make([]float64, len(prices)-period+1)
	lowerBand := make([]float64, len(prices)-period+1)

	for i := period - 1; i < len(prices); i++ {
		sum := 0.0
		for j := i - period + 1; j <= i; j++ {
			sum += prices[j]
		}
		sma := sum / float64(period)

		variance := 0.0
		for j := i - period + 1; j <= i; j++ {
			diff := prices[j] - sma
			variance += diff * diff
		}
		stdDev := math.Sqrt(variance / float64(period))

		idx := i - period + 1
		middleBand[idx] = sma
		upperBand[idx] = sma + (multiplier * stdDev)
		lowerBand[idx] = sma - (multiplier * stdDev)
	}

	return middleBand, upperBand, lowerBand, nil
}

func ATR(highs, lows, closes []float64, period int) ([]float64, error) {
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

	trueRanges := make([]float64, len(closes))
	trueRanges[0] = highs[0] - lows[0]

	for i := 1; i < len(closes); i++ {
		tr1 := highs[i] - lows[i]
		tr2 := math.Abs(highs[i] - closes[i-1])
		tr3 := math.Abs(lows[i] - closes[i-1])
		trueRanges[i] = math.Max(tr1, math.Max(tr2, tr3))
	}

	atr := make([]float64, len(closes)-period+1)

	sum := 0.0
	for i := 0; i < period; i++ {
		sum += trueRanges[i]
	}
	atr[0] = sum / float64(period)

	for i := period; i < len(closes); i++ {
		atr[i-period+1] = (atr[i-period]*float64(period-1) + trueRanges[i]) / float64(period)
	}

	return atr, nil
}
