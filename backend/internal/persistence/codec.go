package persistence

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func EncodeJSON(value any) string {
	if value == nil {
		return "{}"
	}
	bytes, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(bytes)
}

func DecodeJSON(raw string, target any) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		trimmed = "{}"
	}
	return json.Unmarshal([]byte(trimmed), target)
}

func MinorToDecimalString(amountMinor int64) string {
	sign := ""
	value := amountMinor
	if value < 0 {
		sign = "-"
		value = -value
	}
	return fmt.Sprintf("%s%d.%02d", sign, value/100, value%100)
}

func DecimalTextToMinor(raw string) int64 {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0
	}
	negative := false
	if strings.HasPrefix(trimmed, "-") {
		negative = true
		trimmed = strings.TrimPrefix(trimmed, "-")
	}
	parts := strings.SplitN(trimmed, ".", 2)
	whole, _ := strconv.ParseInt(parts[0], 10, 64)
	fraction := int64(0)
	if len(parts) == 2 {
		fractionText := parts[1] + "00"
		fractionText = fractionText[:2]
		fraction, _ = strconv.ParseInt(fractionText, 10, 64)
	}
	result := whole*100 + fraction
	if negative {
		result = -result
	}
	return result
}

func ParseRFC3339Time(raw string) time.Time {
	value, err := time.Parse(time.RFC3339, strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}
	}
	return value
}

func FormatRFC3339Time(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}
