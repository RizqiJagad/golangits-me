package challenge

import (
	"testing"
)

func TestCalculateStats(t *testing.T) {
	tests := []struct {
		name           string
		input          []float64
		expectedMean   float64
		expectedMedian float64
		expectedMode   float64
		expectError    bool
	}{
		{
			name:        "Empty input",
			input:       []float64{},
			expectError: true,
		},
		{
			name:        "Nil input",
			input:       nil,
			expectError: true,
		},
		{
			name:           "Single element",
			input:          []float64{5.0},
			expectedMean:   5.0,
			expectedMedian: 5.0,
			expectedMode:   5.0,
			expectError:    false,
		},
		{
			name:           "Odd number of elements",
			input:          []float64{3.0, 1.0, 2.0, 3.0, 4.0},
			expectedMean:   2.6,
			expectedMedian: 3.0,
			expectedMode:   3.0,
			expectError:    false,
		},
		{
			name:           "Even number of elements",
			input:          []float64{1.0, 3.0, 3.0, 6.0, 8.0, 9.0},
			expectedMean:   5.0,
			expectedMedian: 4.5, // (3.0 + 6.0) / 2
			expectedMode:   3.0,
			expectError:    false,
		},
		{
			name:           "Multiple modes - should pick the one with highest frequency",
			input:          []float64{1.0, 2.0, 2.0, 3.0, 3.0, 3.0},
			expectedMean:   2.3333333333333335,
			expectedMedian: 2.5,
			expectedMode:   3.0,
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mean, median, mode, err := CalculateStats(tt.input)

			if (err != nil) != tt.expectError {
				t.Fatalf("expected error presence: %t, got error: %v", tt.expectError, err)
			}

			if tt.expectError {
				return
			}

			// Tolerance comparison for float64
			const eps = 1e-9
			diffMean := mean - tt.expectedMean
			if diffMean < -eps || diffMean > eps {
				t.Errorf("expected mean %f, got %f", tt.expectedMean, mean)
			}

			diffMedian := median - tt.expectedMedian
			if diffMedian < -eps || diffMedian > eps {
				t.Errorf("expected median %f, got %f", tt.expectedMedian, median)
			}

			if mode != tt.expectedMode {
				t.Errorf("expected mode %f, got %f", tt.expectedMode, mode)
			}
		})
	}
}
