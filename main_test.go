package main

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestToBahtText(t *testing.T) {
	tests := []struct {
		name  string
		input decimal.Decimal
		want  string
	}{
		// Standard Cases
		{"Positive Whole Number", decimal.NewFromInt(1234), "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน"},
		{"Positive with Satang", decimal.NewFromFloat(33333.75), "สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์"},

		// Edge Cases: Zero and Small Decimals
		{"Zero Value", decimal.NewFromInt(0), "ศูนย์บาทถ้วน"},
		{"Only Satang", decimal.NewFromFloat(0.50), "ศูนย์บาทห้าสิบสตางค์"},
		{"Smallest Satang", decimal.NewFromFloat(0.01), "ศูนย์บาทหนึ่งสตางค์"},

		// Edge Cases: Rounding (Financial standard is 2 decimal places)
		{"Round up Satang", decimal.NewFromFloat(10.505), "สิบบาทห้าสิบเอ็ดสตางค์"},

		// Edge Cases: Large Numbers
		{"Millions", decimal.NewFromInt(1000000), "หนึ่งล้านบาทถ้วน"},
		{"Large Complex", decimal.NewFromFloat(1234567.89), "หนึ่งล้านสองแสนสามหมื่นสี่พันห้าร้อยหกสิบเจ็ดบาทแปดสิบเก้าสตางค์"},

		// Edge Case: Negative Values
		{"Negative Value", decimal.NewFromInt(-100), "ลบหนึ่งร้อยบาทถ้วน"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToBahtText(tt.input)
			if got != tt.want {
				t.Errorf("ToBahtText(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
