package strutils

import (
	"slices"
	"strconv"
	"strings"
)

func IsInteger64(s string) bool {
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}

func ToInteger64(s string) int64 {
	i, _ := strconv.ParseInt(s, 10, 64)
	return i
}

func IsFloat64(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func ToFloat64(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

var (
	trueStrings  = []string{"true", "yes", "y"}
	falseStrings = []string{"false", "no", "n"}
)

func IsBool(s string) bool {
	if slices.Contains(trueStrings, strings.ToLower(s)) ||
		slices.Contains(falseStrings, strings.ToLower(s)) {
		return true
	}
	return false
}

func ToBool(s string) bool {
	return slices.Contains(trueStrings, strings.ToLower(s))
}
