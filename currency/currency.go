package currency

import (
	"fmt"
)

// Format formats a float64 as a currency string (e.g., $1,234.56)
func Format(amount float64, symbol string) string {
	return fmt.Sprintf("%s%.2f", symbol, amount)
}

// Parse parses a currency string to float64 (basic, no thousands separator)
func Parse(s string) (float64, error) {
	var amount float64
	_, err := fmt.Sscanf(s, "%f", &amount)
	return amount, err
}
