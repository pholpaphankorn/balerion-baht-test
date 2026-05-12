package main

import (
	"fmt"
	"github.com/anuchito/bahttext"
	"github.com/shopspring/decimal"
)

// ToBahtText converts a decimal.Decimal value to Thai Baht text string.
func ToBahtText(input decimal.Decimal) string {
	// Convert decimal to float64 for the bahttext library
	// we use InexactFloat64 because Thai Baht text usually handles 2 decimal places (satang)
	f, _ := input.Float64()
	return bahttext.Words(f)
}

func main() {
	inputs := []decimal.Decimal{
		decimal.NewFromFloat(1234),
		decimal.NewFromFloat(33333.75),
	}

	for _, input := range inputs {
		result := ToBahtText(input)
		fmt.Printf("Input: %v\nOutput: %s\n\n", input, result)
	}
}
