package services

import "strconv"

func trimTrailingZeros(f float64) string {
	return strconv.FormatFloat(f, 'g', 10, 64)
}
