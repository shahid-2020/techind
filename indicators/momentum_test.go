package indicators

import (
	"math"
	"testing"
)

func TestROC(t *testing.T) {
	t.Run("basic ROC calculation", func(t *testing.T) {
		prices := []float64{10, 11, 12, 13, 14}
		period := 2

		roc, err := ROC(prices, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expectedLen := len(prices) - period
		if len(roc) != expectedLen {
			t.Errorf("expected length %d, got %d", expectedLen, len(roc))
		}

		expected := 20.0 // (12-10)/10*100
		if math.Abs(roc[0]-expected) > 1e-10 {
			t.Errorf("expected %f, got %f", expected, roc[0])
		}
	})

	t.Run("division by zero base price", func(t *testing.T) {
		prices := []float64{0, 1, 2}
		period := 1

		_, err := ROC(prices, period)
		if err == nil || err.Error() != "division by zero in ROC calculation" {
			t.Errorf("expected division by zero error, got %v", err)
		}
	})

	t.Run("invalid period", func(t *testing.T) {
		prices := []float64{1, 2, 3}
		_, err := ROC(prices, 0)
		if err != ErrInvalidPeriod {
			t.Errorf("expected ErrInvalidPeriod, got %v", err)
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		prices := []float64{1}
		_, err := ROC(prices, 2)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
	})

	t.Run("negative price error", func(t *testing.T) {
		prices := []float64{1, -2, 3}
		_, err := ROC(prices, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
	})

	t.Run("ROC zero when all prices constant", func(t *testing.T) {
		prices := []float64{5, 5, 5, 5, 5}
		roc, _ := ROC(prices, 2)
		for i, v := range roc {
			if math.Abs(v) > 1e-10 {
				t.Errorf("expected ROC=0 at %d, got %f", i, v)
			}
		}
	})

	t.Run("ROC sign matches price trend", func(t *testing.T) {
		up := []float64{1, 2, 3, 4, 5}
		down := []float64{5, 4, 3, 2, 1}

		rocUp, _ := ROC(up, 1)
		rocDown, _ := ROC(down, 1)

		for _, v := range rocUp {
			if v <= 0 {
				t.Errorf("expected positive ROC, got %f", v)
			}
		}
		for _, v := range rocDown {
			if v >= 0 {
				t.Errorf("expected negative ROC, got %f", v)
			}
		}
	})
}

func TestCCI(t *testing.T) {
	t.Run("basic CCI calculation", func(t *testing.T) {
		highs := []float64{10, 11, 12, 13, 14}
		lows := []float64{9, 10, 11, 12, 13}
		closes := []float64{9.5, 10.5, 11.5, 12.5, 13.5}
		period := 3

		cci, err := CCI(highs, lows, closes, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expectedLen := len(closes) - period + 1
		if len(cci) != expectedLen {
			t.Errorf("expected length %d, got %d", expectedLen, len(cci))
		}
	})

	t.Run("mismatched lengths", func(t *testing.T) {
		highs := []float64{10, 11}
		lows := []float64{9}
		closes := []float64{9, 10}
		_, err := CCI(highs, lows, closes, 2)
		if err == nil {
			t.Error("expected error for mismatched lengths, got nil")
		}
	})

	t.Run("negative price error", func(t *testing.T) {
		highs := []float64{10, -11, 12}
		lows := []float64{9, 10, 11}
		closes := []float64{9, 10, 11}
		_, err := CCI(highs, lows, closes, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		highs := []float64{10}
		lows := []float64{9}
		closes := []float64{9}
		_, err := CCI(highs, lows, closes, 2)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
	})

	t.Run("invalid period", func(t *testing.T) {
		highs := []float64{10, 11}
		lows := []float64{9, 10}
		closes := []float64{9, 10}
		_, err := CCI(highs, lows, closes, 0)
		if err != ErrInvalidPeriod {
			t.Errorf("expected ErrInvalidPeriod, got %v", err)
		}
	})

	t.Run("mean deviation zero multiple windows", func(t *testing.T) {
		highs := []float64{5, 5, 5, 5, 5}
		lows := []float64{5, 5, 5, 5, 5}
		closes := []float64{5, 5, 5, 5, 5}
		period := 2

		cci, err := CCI(highs, lows, closes, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, v := range cci {
			if v != 0 {
				t.Errorf("expected 0 when mean deviation is 0, got %f", v)
			}
		}
	})

	t.Run("CCI around 0 for steady uptrend", func(t *testing.T) {
		highs := []float64{1, 2, 3, 4, 5}
		lows := []float64{1, 2, 3, 4, 5}
		closes := []float64{1, 2, 3, 4, 5}
		period := 2

		cci, _ := CCI(highs, lows, closes, period)
		for _, v := range cci {
			if math.Abs(v) > 200 {
				t.Errorf("expected CCI in reasonable range, got %f", v)
			}
		}
	})

	t.Run("CCI returns 0 for constant prices", func(t *testing.T) {
		highs := []float64{5, 5, 5, 5, 5}
		lows := []float64{5, 5, 5, 5, 5}
		closes := []float64{5, 5, 5, 5, 5}
		period := 3

		cci, _ := CCI(highs, lows, closes, period)
		for _, v := range cci {
			if v != 0 {
				t.Errorf("expected 0 for constant prices, got %f", v)
			}
		}
	})
}
