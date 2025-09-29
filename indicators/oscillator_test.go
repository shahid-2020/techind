package indicators

import (
	"math"
	"testing"
)

func TestRSI(t *testing.T) {
	t.Run("basic RSI calculation (Wilder's)", func(t *testing.T) {
		prices := []float64{44.34, 44.09, 44.15, 43.61, 44.33,
			44.83, 45.10, 45.42, 45.84, 46.08,
			45.89, 46.03, 45.61, 46.28, 46.28}
		period := 14

		result, err := RSI(prices, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != len(prices)-period {
			t.Errorf("expected length %d, got %d", len(prices)-period, len(result))
		}
		if math.Abs(result[0]-70.53) > 0.5 {
			t.Errorf("expected ~70.53, got %f", result[0])
		}
	})

	t.Run("RSI rising trend is high", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5, 6, 7}
		result, _ := RSI(prices, 3)
		if result[len(result)-1] < 70 {
			t.Errorf("expected high RSI, got %f", result[len(result)-1])
		}
	})

	t.Run("RSI falling trend is low", func(t *testing.T) {
		prices := []float64{7, 6, 5, 4, 3, 2, 1}
		result, _ := RSI(prices, 3)
		if result[len(result)-1] > 30 {
			t.Errorf("expected low RSI, got %f", result[len(result)-1])
		}
	})

	t.Run("RSI stable prices edge", func(t *testing.T) {
		prices := []float64{10, 10, 10, 10}
		result, _ := RSI(prices, 2)
		for _, v := range result {
			if v != 100.0 && v != 0.0 {
				t.Errorf("expected edge value, got %f", v)
			}
		}
	})

	t.Run("RSI rejects negative prices", func(t *testing.T) {
		_, err := RSI([]float64{10, -5, 15}, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
	})

	t.Run("RSI insufficient data", func(t *testing.T) {
		_, err := RSI([]float64{1, 2, 3}, 5)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
	})

	t.Run("RSI invalid period", func(t *testing.T) {
		_, err := RSI([]float64{1, 2, 3}, 0)
		if err != ErrInvalidPeriod {
			t.Errorf("expected ErrInvalidPeriod, got %v", err)
		}
	})

	t.Run("RSI smoothing reduces volatility", func(t *testing.T) {
		prices := []float64{1, 2, 1, 2, 1, 2, 1, 2}
		result, _ := RSI(prices, 2)
		minVal, maxVal := 1e9, -1e9
		for _, v := range result {
			if v < minVal {
				minVal = v
			}
			if v > maxVal {
				maxVal = v
			}
		}
		if maxVal-minVal > 90 {
			t.Errorf("RSI range too wide: min=%f max=%f", minVal, maxVal)
		}
	})

	t.Run("RSI avgLoss = 0 => RSI=100", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5}
		result, _ := RSI(prices, 2)
		if result[len(result)-1] != 100 {
			t.Errorf("expected 100 RSI when no losses, got %f", result[len(result)-1])
		}
	})

	t.Run("RSI avgGain = 0 => RSI=0", func(t *testing.T) {
		prices := []float64{5, 4, 3, 2, 1}
		result, _ := RSI(prices, 2)
		if result[len(result)-1] != 0 {
			t.Errorf("expected 0 RSI when no gains, got %f", result[len(result)-1])
		}
	})

	t.Run("RSI with period=1", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4}
		result, err := RSI(prices, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != len(prices)-1 {
			t.Errorf("expected length %d, got %d", len(prices)-1, len(result))
		}
	})
}

func TestStochastic(t *testing.T) {
	t.Run("basic stochastic calculation", func(t *testing.T) {
		highs := []float64{10, 11, 12, 13, 14}
		lows := []float64{5, 6, 7, 8, 9}
		closes := []float64{7, 9, 11, 13, 14}
		period := 3

		kValues, dValues, err := Stochastic(highs, lows, closes, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(kValues) != len(closes)-period+1 {
			t.Errorf("expected kValues length %d, got %d", len(closes)-period+1, len(kValues))
		}
		if len(dValues) != len(kValues)-2 {
			t.Errorf("expected dValues length %d, got %d", len(kValues)-2, len(dValues))
		}
		for i, v := range kValues {
			if v < 0 || v > 100 {
				t.Errorf("K[%d] out of range: %f", i, v)
			}
		}
	})

	t.Run("constant highs/lows => K=50", func(t *testing.T) {
		highs := []float64{10, 10, 10}
		lows := []float64{10, 10, 10}
		closes := []float64{10, 10, 10}
		period := 2

		kValues, dValues, err := Stochastic(highs, lows, closes, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, v := range kValues {
			if math.Abs(v-50.0) > 1e-10 {
				t.Errorf("expected 50.0, got %f", v)
			}
		}
		for _, v := range dValues {
			if math.Abs(v-50.0) > 1e-10 {
				t.Errorf("expected 50.0, got %f", v)
			}
		}
	})

	t.Run("input mismatch rejected", func(t *testing.T) {
		highs := []float64{10, 11}
		lows := []float64{5, 6}
		closes := []float64{7}
		_, _, err := Stochastic(highs, lows, closes, 2)
		if err == nil {
			t.Error("expected error for mismatched lengths")
		}
	})

	t.Run("negative prices rejected", func(t *testing.T) {
		highs := []float64{10, -11, 12}
		lows := []float64{5, 6, 7}
		closes := []float64{6, 7, 8}
		_, _, err := Stochastic(highs, lows, closes, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		highs := []float64{10, 11}
		lows := []float64{5, 6}
		closes := []float64{7, 8}
		_, _, err := Stochastic(highs, lows, closes, 5)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
	})

	t.Run("period = 1 gives 100%K", func(t *testing.T) {
		highs := []float64{10, 11, 12}
		lows := []float64{9, 10, 11}
		closes := []float64{10, 11, 12}
		kValues, _, _ := Stochastic(highs, lows, closes, 1)
		for _, v := range kValues {
			if v != 100 {
				t.Errorf("expected 100%%K, got %f", v)
			}
		}
	})

	t.Run("return empty dValues when kValues < 3", func(t *testing.T) {
		highs := []float64{1, 2}
		lows := []float64{0, 1}
		closes := []float64{1, 2}
		k, d, err := Stochastic(highs, lows, closes, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(d) != 0 {
			t.Errorf("expected empty dValues, got %v", d)
		}
		if len(k) != 1 {
			t.Errorf("expected 1 kValue, got %v", k)
		}
	})

	t.Run("dValues length=1 when exactly 3 kValues", func(t *testing.T) {
		highs := []float64{1, 2, 3, 4, 5}
		lows := []float64{1, 2, 3, 4, 5}
		closes := []float64{1, 2, 3, 4, 5}
		period := 3
		k, d, err := Stochastic(highs, lows, closes, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(k) != 3 {
			t.Errorf("expected 3 kValues, got %d", len(k))
		}
		if len(d) != 1 {
			t.Errorf("expected 1 dValue, got %d", len(d))
		}
	})
}

func TestWilliamsR(t *testing.T) {
	t.Run("basic Williams %R calculation", func(t *testing.T) {
		highs := []float64{10, 12, 14, 16}
		lows := []float64{5, 6, 7, 8}
		closes := []float64{7, 10, 12, 15}
		period := 3

		result, err := WilliamsR(highs, lows, closes, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != len(closes)-period+1 {
			t.Errorf("expected length %d, got %d", len(closes)-period+1, len(result))
		}
		for i, v := range result {
			if v < -100 || v > 0 {
				t.Errorf("R[%d] out of range: %f", i, v)
			}
		}
	})

	t.Run("constant highs/lows => -50", func(t *testing.T) {
		highs := []float64{10, 10, 10}
		lows := []float64{10, 10, 10}
		closes := []float64{10, 10, 10}
		period := 2

		result, err := WilliamsR(highs, lows, closes, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, v := range result {
			if math.Abs(v-(-50.0)) > 1e-10 {
				t.Errorf("expected -50.0, got %f", v)
			}
		}
	})

	t.Run("input mismatch rejected", func(t *testing.T) {
		highs := []float64{10, 12}
		lows := []float64{5}
		closes := []float64{6, 7}
		_, err := WilliamsR(highs, lows, closes, 2)
		if err == nil {
			t.Error("expected error for mismatched lengths")
		}
	})

	t.Run("negative prices rejected", func(t *testing.T) {
		highs := []float64{10, -12, 14}
		lows := []float64{5, 6, 7}
		closes := []float64{6, 7, 8}
		_, err := WilliamsR(highs, lows, closes, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		highs := []float64{10, 11}
		lows := []float64{5, 6}
		closes := []float64{7, 8}
		_, err := WilliamsR(highs, lows, closes, 5)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
	})

	t.Run("close at highest high => %R=0", func(t *testing.T) {
		highs := []float64{10, 12, 14}
		lows := []float64{5, 6, 7}
		closes := []float64{14, 14, 14}
		result, _ := WilliamsR(highs, lows, closes, 3)
		for _, v := range result {
			if v != 0 {
				t.Errorf("expected 0, got %f", v)
			}
		}
	})

	t.Run("close at lowest low => %R=-100", func(t *testing.T) {
		highs := []float64{10, 12, 14}
		lows := []float64{5, 6, 7}
		closes := []float64{5, 5, 5}
		result, _ := WilliamsR(highs, lows, closes, 3)
		for _, v := range result {
			if v != -100 {
				t.Errorf("expected -100, got %f", v)
			}
		}
	})

	t.Run("highest==lowest fallback returns -50", func(t *testing.T) {
		highs := []float64{10, 10, 10}
		lows := []float64{10, 10, 10}
		closes := []float64{10, 10, 10}
		r, err := WilliamsR(highs, lows, closes, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, v := range r {
			if v != -50 {
				t.Errorf("expected -50 fallback, got %f", v)
			}
		}
	})
}
