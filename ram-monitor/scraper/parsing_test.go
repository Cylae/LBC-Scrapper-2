package scraper

import (
	"testing"
)

func TestParsePrice(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
		hasError bool
	}{
		{"130,00 EUR", 130.00, false},
		{"159.99 €", 159.99, false},
		{"EUR 140,50", 140.50, false},
		{"US $100.00", 100.00, false},
		{"approx. 100,00 EUR", 100.00, false},
		{"invalid", 0, true},
		{"", 0, true},
	}

	for _, test := range tests {
		val, err := parsePrice(test.input)
		if test.hasError {
			if err == nil {
				t.Errorf("Expected error for input '%s', got nil", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input '%s': %v", test.input, err)
			}
			if val != test.expected {
				t.Errorf("Expected %.2f for input '%s', got %.2f", test.expected, test.input, val)
			}
		}
	}
}
