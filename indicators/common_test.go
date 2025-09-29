package indicators

import (
	"math"
	"testing"
)

func TestValidatePeriod(t *testing.T) {
	tests := []struct {
		name        string
		data        []float64
		period      int
		expectedErr error
	}{
		{
			name:        "valid period and sufficient data",
			data:        []float64{1, 2, 3, 4, 5},
			period:      3,
			expectedErr: nil,
		},
		{
			name:        "insufficient data",
			data:        []float64{1, 2},
			period:      5,
			expectedErr: ErrInsufficientData,
		},
		{
			name:        "zero period",
			data:        []float64{1, 2, 3},
			period:      0,
			expectedErr: ErrInvalidPeriod,
		},
		{
			name:        "negative period",
			data:        []float64{1, 2, 3},
			period:      -1,
			expectedErr: ErrInvalidPeriod,
		},
		{
			name:        "exact data length match",
			data:        []float64{1, 2, 3, 4, 5},
			period:      5,
			expectedErr: nil,
		},
		{
			name:        "empty data slice",
			data:        []float64{},
			period:      1,
			expectedErr: ErrInsufficientData,
		},
		{
			name:        "nil data slice",
			data:        nil,
			period:      1,
			expectedErr: ErrInsufficientData,
		},
		{
			name:        "period of 1 with data",
			data:        []float64{1.0},
			period:      1,
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePeriod(tt.data, tt.period)

			if tt.expectedErr == nil {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err != tt.expectedErr {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			}
		})
	}
}

func TestValidatePrices(t *testing.T) {
	tests := []struct {
		name        string
		prices      []float64
		expectedErr error
	}{
		{
			name:        "all positive prices",
			prices:      []float64{1.0, 2.5, 3.3},
			expectedErr: nil,
		},
		{
			name:        "all zero prices",
			prices:      []float64{0, 0, 0},
			expectedErr: nil,
		},
		{
			name:        "mixed positive and zero",
			prices:      []float64{10.0, 0.0, 5.5},
			expectedErr: nil,
		},
		{
			name:        "contains negative price",
			prices:      []float64{5.0, -1.0, 3.0},
			expectedErr: ErrNegativePrice,
		},
		{
			name:        "single negative price",
			prices:      []float64{-100.0},
			expectedErr: ErrNegativePrice,
		},
		{
			name:        "empty slice",
			prices:      []float64{},
			expectedErr: nil,
		},
		{
			name:        "nil slice",
			prices:      nil,
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePrices(tt.prices)

			if tt.expectedErr == nil {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.expectedErr)
				} else if err != tt.expectedErr {
					t.Errorf("expected error %v, got %v", tt.expectedErr, err)
				}
			}
		})
	}
}

func TestPriceChanges(t *testing.T) {
	tests := []struct {
		name     string
		prices   []float64
		expected []float64
	}{
		{
			name:     "positive increasing prices",
			prices:   []float64{1, 2, 3, 4, 5},
			expected: []float64{1, 1, 1, 1},
		},
		{
			name:     "mixed price changes",
			prices:   []float64{10, 8, 12, 9, 15},
			expected: []float64{-2, 4, -3, 6},
		},
		{
			name:     "decreasing prices",
			prices:   []float64{5, 4, 3, 2, 1},
			expected: []float64{-1, -1, -1, -1},
		},
		{
			name:     "stable prices",
			prices:   []float64{10, 10, 10, 10, 10},
			expected: []float64{0, 0, 0, 0},
		},
		{
			name:     "single price",
			prices:   []float64{100},
			expected: []float64{},
		},
		{
			name:     "empty prices",
			prices:   []float64{},
			expected: []float64{},
		},
		{
			name:     "two prices",
			prices:   []float64{50, 60},
			expected: []float64{10},
		},
		{
			name:     "prices with decimals",
			prices:   []float64{1.5, 2.3, 1.8, 3.1},
			expected: []float64{0.8, -0.5, 1.3},
		},
		{
			name:     "large price movements",
			prices:   []float64{1000, 1200, 900, 1500},
			expected: []float64{200, -300, 600},
		},
		{
			name:     "negative prices",
			prices:   []float64{-10, -5, -8, -3},
			expected: []float64{5, -3, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := priceChanges(tt.prices)

			if len(result) != len(tt.expected) {
				t.Errorf("expected %d changes, got %d", len(tt.expected), len(result))
				return
			}

			for i, expectedChange := range tt.expected {
				if math.Abs(result[i]-expectedChange) > 1e-10 {
					t.Errorf("change at index %d: expected %f, got %f",
						i, expectedChange, result[i])
				}
			}
		})
	}
}

func TestPriceChanges_EdgeCases(t *testing.T) {
	t.Run("nil slice", func(t *testing.T) {
		result := priceChanges(nil)
		if result == nil {
			t.Error("expected empty slice, got nil")
		}
		if len(result) != 0 {
			t.Errorf("expected empty slice, got %v with length %d", result, len(result))
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		result := priceChanges([]float64{})
		if result == nil {
			t.Error("expected empty slice, got nil")
		}
		if len(result) != 0 {
			t.Errorf("expected empty slice, got %v with length %d", result, len(result))
		}
	})

	t.Run("very small changes", func(t *testing.T) {
		prices := []float64{1.0000001, 1.0000002, 1.00000015}
		result := priceChanges(prices)
		expected := []float64{0.0000001, -0.00000005}

		if len(result) != len(expected) {
			t.Errorf("expected %d changes, got %d", len(expected), len(result))
			return
		}

		for i := range expected {
			if math.Abs(result[i]-expected[i]) > 1e-10 {
				t.Errorf("small change at index %d: expected %f, got %f",
					i, expected[i], result[i])
			}
		}
	})

	t.Run("single element slice", func(t *testing.T) {
		prices := []float64{100.0}
		result := priceChanges(prices)
		if len(result) != 0 {
			t.Errorf("expected empty slice for single element, got %v with length %d", result, len(result))
		}
	})
}

func TestPriceChanges_PropertyBased(t *testing.T) {
	t.Run("result length is always n-1", func(t *testing.T) {
		testCases := [][]float64{
			{1, 2, 3},
			{1},
			{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			{100, 200},
		}

		for _, prices := range testCases {
			result := priceChanges(prices)
			expectedLength := len(prices) - 1
			if len(prices) > 0 && len(result) != expectedLength {
				t.Errorf("for prices length %d, expected result length %d, got %d",
					len(prices), expectedLength, len(result))
			}
		}
	})

	t.Run("sum of changes equals total change", func(t *testing.T) {
		testCases := [][]float64{
			{1, 2, 3, 4, 5},
			{10, 5, 15, 10},
			{100, 120, 110, 130},
		}

		for _, prices := range testCases {
			if len(prices) < 2 {
				continue
			}

			changes := priceChanges(prices)
			totalChange := prices[len(prices)-1] - prices[0]

			sumOfChanges := 0.0
			for _, change := range changes {
				sumOfChanges += change
			}

			if math.Abs(totalChange-sumOfChanges) > 1e-10 {
				t.Errorf("total change mismatch: expected %f, got %f",
					totalChange, sumOfChanges)
			}
		}
	})
}

func TestErrorConsistency(t *testing.T) {
	tests := []struct {
		err      error
		expected string
	}{
		{ErrInsufficientData, "insufficient data for calculation"},
		{ErrInvalidPeriod, "period must be positive"},
		{ErrNegativePrice, "price cannot be negative"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if tt.err.Error() != tt.expected {
				t.Errorf("expected error message '%s', got '%s'",
					tt.expected, tt.err.Error())
			}
		})
	}
}

func TestPriceChanges_ApproximateEquality(t *testing.T) {
	prices := []float64{1.1, 2.2, 3.3}
	result := priceChanges(prices)
	expected := []float64{1.1, 1.1}

	for i := range expected {
		if !almostEqual(result[i], expected[i], 1e-10) {
			t.Errorf("change at index %d: expected %f, got %f",
				i, expected[i], result[i])
		}
	}
}

func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}
