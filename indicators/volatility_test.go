package indicators

import (
	"math"
	"testing"
)

func TestBollingerBands(t *testing.T) {
	t.Run("basic calculation", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5}
		period := 3
		multiplier := 2.0

		mid, up, low, err := BollingerBands(prices, period, multiplier)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(mid) != len(prices)-period+1 {
			t.Errorf("expected mid length %d, got %d", len(prices)-period+1, len(mid))
		}
		if len(up) != len(mid) || len(low) != len(mid) {
			t.Errorf("bands length mismatch: mid=%d, up=%d, low=%d", len(mid), len(up), len(low))
		}

		expectedMid := 2.0
		if math.Abs(mid[0]-expectedMid) > 1e-10 {
			t.Errorf("expected first mid %f, got %f", expectedMid, mid[0])
		}
	})

	t.Run("negative prices error", func(t *testing.T) {
		prices := []float64{1, -2, 3}
		_, _, _, err := BollingerBands(prices, 2, 2.0)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		prices := []float64{1}
		_, _, _, err := BollingerBands(prices, 3, 2.0)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
	})

	t.Run("invalid period", func(t *testing.T) {
		prices := []float64{1, 2, 3}
		_, _, _, err := BollingerBands(prices, 0, 2.0)
		if err != ErrInvalidPeriod {
			t.Errorf("expected ErrInvalidPeriod, got %v", err)
		}
	})

	t.Run("bands order property", func(t *testing.T) {
		prices := []float64{10, 11, 12, 13, 14, 15}
		period := 3
		multiplier := 2.0

		mid, up, low, _ := BollingerBands(prices, period, multiplier)

		for i := range mid {
			if !(up[i] >= mid[i] && mid[i] >= low[i]) {
				t.Errorf("expected up >= mid >= low at %d, got up=%f mid=%f low=%f",
					i, up[i], mid[i], low[i])
			}
		}
	})
}

func TestATR(t *testing.T) {
	t.Run("basic calculation", func(t *testing.T) {
		highs := []float64{10, 12, 14, 13, 15}
		lows := []float64{8, 10, 12, 11, 13}
		closes := []float64{9, 11, 13, 12, 14}
		period := 3

		atr, err := ATR(highs, lows, closes, period)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expectedLen := len(closes) - period + 1
		if len(atr) != expectedLen {
			t.Errorf("expected length %d, got %d", expectedLen, len(atr))
		}

		if atr[0] <= 0 {
			t.Errorf("expected positive ATR, got %f", atr[0])
		}
	})

	t.Run("mismatched lengths", func(t *testing.T) {
		highs := []float64{1, 2}
		lows := []float64{1}
		closes := []float64{1, 2}
		_, err := ATR(highs, lows, closes, 2)
		if err == nil {
			t.Error("expected error for mismatched lengths, got nil")
		}
	})

	t.Run("negative prices error", func(t *testing.T) {
		highs := []float64{1, -2, 3}
		lows := []float64{0, 1, 2}
		closes := []float64{0, 1, 2}
		_, err := ATR(highs, lows, closes, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		highs := []float64{10}
		lows := []float64{9}
		closes := []float64{9}
		_, err := ATR(highs, lows, closes, 2)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
	})

	t.Run("invalid period", func(t *testing.T) {
		highs := []float64{10, 11}
		lows := []float64{9, 10}
		closes := []float64{9, 10}
		_, err := ATR(highs, lows, closes, 0)
		if err != ErrInvalidPeriod {
			t.Errorf("expected ErrInvalidPeriod, got %v", err)
		}
	})

	t.Run("ATR is non-negative", func(t *testing.T) {
		highs := []float64{10, 12, 14, 13, 15}
		lows := []float64{8, 10, 12, 11, 13}
		closes := []float64{9, 11, 13, 12, 14}
		period := 3

		atr, _ := ATR(highs, lows, closes, period)
		for i, v := range atr {
			if v < 0 {
				t.Errorf("ATR[%d] should be non-negative, got %f", i, v)
			}
		}
	})
}
