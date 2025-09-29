package indicators

import (
	"math"
	"testing"
)

func TestSMA(t *testing.T) {
	t.Run("basic SMA calculation", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		expected := []float64{2, 3, 4, 5, 6, 7, 8, 9}
		result, err := SMA(prices, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		compareSlices(t, expected, result)
	})

	t.Run("period 1 returns prices", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5}
		expected := []float64{1, 2, 3, 4, 5}
		result, _ := SMA(prices, 1)
		compareSlices(t, expected, result)
	})

	t.Run("decimal prices", func(t *testing.T) {
		prices := []float64{1.5, 2.5, 3.5, 4.5}
		expected := []float64{2.0, 3.0, 4.0}
		result, _ := SMA(prices, 2)
		compareSlices(t, expected, result)
	})

	t.Run("negative prices rejected", func(t *testing.T) {
		prices := []float64{-1, -2, -3}
		result, err := SMA(prices, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
		if result != nil {
			t.Errorf("expected nil result, got %v", result)
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		prices := []float64{1, 2}
		result, err := SMA(prices, 3)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
		if result != nil {
			t.Errorf("expected nil result")
		}
	})

	t.Run("invalid period", func(t *testing.T) {
		prices := []float64{1, 2, 3}
		result, err := SMA(prices, 0)
		if err != ErrInvalidPeriod {
			t.Errorf("expected ErrInvalidPeriod, got %v", err)
		}
		if result != nil {
			t.Errorf("expected nil result")
		}
	})

	t.Run("exact data length", func(t *testing.T) {
		prices := []float64{1, 2, 3}
		expected := []float64{2}
		result, _ := SMA(prices, 3)
		compareSlices(t, expected, result)
	})
}

func TestEMA(t *testing.T) {
	t.Run("basic EMA calculation", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5}
		expected := []float64{2.0, 3.0, 4.0}
		result, _ := EMA(prices, 3)
		compareSlices(t, expected, result)
	})

	t.Run("period 1 returns prices", func(t *testing.T) {
		prices := []float64{1, 2, 3}
		expected := []float64{1, 2, 3}
		result, _ := EMA(prices, 1)
		compareSlices(t, expected, result)
	})

	t.Run("stable prices", func(t *testing.T) {
		prices := []float64{10, 10, 10, 10}
		expected := []float64{10, 10}
		result, _ := EMA(prices, 3)
		compareSlices(t, expected, result)
	})

	t.Run("decreasing prices", func(t *testing.T) {
		prices := []float64{5, 4, 3, 2, 1}
		expected := []float64{4.0, 3.0, 2.0}
		result, _ := EMA(prices, 3)
		compareSlices(t, expected, result)
	})

	t.Run("negative prices rejected", func(t *testing.T) {
		prices := []float64{-1, -2, -3}
		result, err := EMA(prices, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
		if result != nil {
			t.Errorf("expected nil result")
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		prices := []float64{1, 2}
		result, err := EMA(prices, 3)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
		if result != nil {
			t.Errorf("expected nil result")
		}
	})
}

func TestMACD(t *testing.T) {
	t.Run("basic MACD calculation", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5, 6, 7}
		macdLine, signalLine, histogram, err := MACD(prices, 2, 3, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(macdLine) != len(signalLine) || len(signalLine) != len(histogram) {
			t.Errorf("length mismatch: macd=%d signal=%d hist=%d",
				len(macdLine), len(signalLine), len(histogram))
		}
		for i := range histogram {
			if math.Abs(histogram[i]-(macdLine[i]-signalLine[i])) > 1e-10 {
				t.Errorf("histogram mismatch at %d", i)
			}
		}
	})

	t.Run("fast period >= slow period", func(t *testing.T) {
		prices := []float64{1, 2, 3}
		_, _, _, err := MACD(prices, 3, 2, 2)
		if err == nil {
			t.Error("expected error for invalid periods")
		}
	})

	t.Run("insufficient data", func(t *testing.T) {
		prices := []float64{1, 2}
		_, _, _, err := MACD(prices, 2, 3, 2)
		if err == nil {
			t.Error("expected ErrInsufficientData")
		}
	})

	t.Run("signal line smoothing", func(t *testing.T) {
		prices := []float64{10, 11, 12, 11, 10, 12}
		macdLine, signalLine, _, _ := MACD(prices, 2, 3, 2)
		if avgDelta(signalLine) >= avgDelta(macdLine) {
			t.Errorf("expected signal smoother than macd")
		}
	})

	t.Run("negative prices rejected", func(t *testing.T) {
		prices := []float64{-10, -20, -30}
		_, _, _, err := MACD(prices, 2, 3, 2)
		if err != ErrNegativePrice {
			t.Errorf("expected ErrNegativePrice, got %v", err)
		}
	})

	t.Run("signal period too large", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5}
		_, _, _, err := MACD(prices, 2, 3, 10)
		if err != ErrInsufficientData {
			t.Errorf("expected ErrInsufficientData, got %v", err)
		}
	})

	t.Run("MACD histogram equals zero when macd==signal", func(t *testing.T) {
		prices := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		macd, signal, hist, _ := MACD(prices, 2, 3, 2)
		for i := range macd {
			if math.Abs((macd[i]-signal[i])-hist[i]) > 1e-10 {
				t.Errorf("expected histogram = macd - signal, got %f", hist[i])
			}
		}
	})
}

func TestSmaNoValidation(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5}
	expected := []float64{1.5, 2.5, 3.5, 4.5}
	result, _ := smaNoValidation(values, 2)
	compareSlices(t, expected, result)
}

func TestSmaNoValidation_WithNegatives(t *testing.T) {
	values := []float64{-5, -3, -1, 1, 3}
	expected := []float64{-3.0, -1.0, 1.0}
	result, _ := smaNoValidation(values, 3)
	compareSlices(t, expected, result)
}

func TestEmaNoValidation(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5}
	expected := []float64{2.0, 3.0, 4.0}
	result, _ := emaNoValidation(values, 3)
	compareSlices(t, expected, result)
}

func TestEmaNoValidation_WithNegatives(t *testing.T) {
	values := []float64{-5, -3, -1, 1, 3}
	expected := []float64{-3.0, -1.0, 1.0}
	result, _ := emaNoValidation(values, 3)
	compareSlices(t, expected, result)
}

func compareSlices(t *testing.T, expected, actual []float64) {
	t.Helper()
	if len(expected) != len(actual) {
		t.Fatalf("length mismatch: expected %d, got %d", len(expected), len(actual))
	}
	for i := range expected {
		if math.Abs(expected[i]-actual[i]) > 1e-10 {
			t.Errorf("index %d: expected %f, got %f", i, expected[i], actual[i])
		}
	}
}

func avgDelta(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	sum := 0.0
	for i := 1; i < len(xs); i++ {
		sum += math.Abs(xs[i] - xs[i-1])
	}
	return sum / float64(len(xs)-1)
}
