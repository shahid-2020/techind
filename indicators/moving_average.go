package indicators

import "errors"

func smaNoValidation(values []float64, period int) ([]float64, error) {
	if err := validatePeriod(values, period); err != nil {
		return nil, err
	}

	result := make([]float64, len(values)-period+1)
	for i := period - 1; i < len(values); i++ {
		sum := 0.0
		for j := i - period + 1; j <= i; j++ {
			sum += values[j]
		}
		result[i-period+1] = sum / float64(period)
	}
	return result, nil
}

func emaNoValidation(values []float64, period int) ([]float64, error) {
	if err := validatePeriod(values, period); err != nil {
		return nil, err
	}

	result := make([]float64, len(values))
	multiplier := 2.0 / (float64(period) + 1.0)

	sum := 0.0
	for i := 0; i < period; i++ {
		sum += values[i]
	}
	result[period-1] = sum / float64(period)

	for i := period; i < len(values); i++ {
		result[i] = (values[i]-result[i-1])*multiplier + result[i-1]
	}

	return result[period-1:], nil
}

func SMA(prices []float64, period int) ([]float64, error) {
	if err := validatePrices(prices); err != nil {
		return nil, err
	}
	return smaNoValidation(prices, period)
}

func EMA(prices []float64, period int) ([]float64, error) {
	if err := validatePrices(prices); err != nil {
		return nil, err
	}
	return emaNoValidation(prices, period)
}

func MACD(prices []float64, fastPeriod, slowPeriod, signalPeriod int) ([]float64, []float64, []float64, error) {
	if fastPeriod >= slowPeriod {
		return nil, nil, nil, errors.New("fast period must be less than slow period")
	}
	if err := validatePrices(prices); err != nil {
		return nil, nil, nil, err
	}

	fastEMA, err := emaNoValidation(prices, fastPeriod)
	if err != nil {
		return nil, nil, nil, err
	}
	slowEMA, err := emaNoValidation(prices, slowPeriod)
	if err != nil {
		return nil, nil, nil, err
	}

	if len(fastEMA) < len(slowEMA) {
		return nil, nil, nil, ErrInsufficientData
	}
	fastEMA = fastEMA[len(fastEMA)-len(slowEMA):]

	macdLine := make([]float64, len(slowEMA))
	for i := 0; i < len(slowEMA); i++ {
		macdLine[i] = fastEMA[i] - slowEMA[i]
	}

	if len(macdLine) < signalPeriod {
		return nil, nil, nil, ErrInsufficientData
	}

	signalLine, err := emaNoValidation(macdLine, signalPeriod)
	if err != nil {
		return nil, nil, nil, err
	}

	histogram := make([]float64, len(signalLine))
	for i := 0; i < len(signalLine); i++ {
		histogram[i] = macdLine[i+len(macdLine)-len(signalLine)] - signalLine[i]
	}

	return macdLine[len(macdLine)-len(histogram):], signalLine, histogram, nil
}
