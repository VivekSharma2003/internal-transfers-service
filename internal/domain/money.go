package domain

import (
	"fmt"
	"strconv"
	"strings"
)

const scale = int64(100000) // 5 decimal places

// ParseAmount converts a decimal string representation into an integer amount
// scaled by 1e5. It accepts up to 5 fractional digits and rejects negatives.
func ParseAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("amount is required")
	}

	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("amount cannot be negative")
	}

	parts := strings.SplitN(s, ".", 2)
	intPart := parts[0]
	fracPart := ""
	if len(parts) == 2 {
		fracPart = parts[1]
	}

	if fracPart == "" {
		fracPart = "0"
	}

	if len(fracPart) > 5 {
		return 0, fmt.Errorf("too many fractional digits (max 5)")
	}

	// pad fractional part to 5 digits
	for len(fracPart) < 5 {
		fracPart += "0"
	}

	combined := intPart + fracPart
	// handle possible leading '+' sign
	combined = strings.TrimPrefix(combined, "+")

	val, err := strconv.ParseInt(combined, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount: %w", err)
	}

	return val, nil
}

// FormatAmount converts a scaled integer amount back to a decimal string
// with exactly 5 fractional digits.
func FormatAmount(amount int64) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = -amount
	}

	intPart := amount / scale
	fracPart := amount % scale

	return fmt.Sprintf("%s%d.%05d", sign, intPart, fracPart)
}


