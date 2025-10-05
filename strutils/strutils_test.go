package strutils_test

import (
	"testing"

	"github.com/cqroot/gutils/strutils"
	"github.com/stretchr/testify/require"
)

type Testcase[T comparable] struct {
	Input    string
	IsT      bool
	Expected T
}

func TestToInteger(t *testing.T) {
	for _, testcase := range []Testcase[int64]{
		{Input: "0", IsT: true, Expected: 0},
		{Input: "1", IsT: true, Expected: 1},
		{Input: "011", IsT: true, Expected: 11},
		{Input: "1.1", IsT: false, Expected: 0},
		{Input: "0b11", IsT: false, Expected: 0},
		{Input: "0x11", IsT: false, Expected: 0},
	} {
		require.Equal(t, testcase.IsT, strutils.IsInteger64(testcase.Input), testcase.Input)
		require.Equal(t, testcase.Expected, strutils.ToInteger64(testcase.Input), testcase.Input)
	}
}

func TestToFloat(t *testing.T) {
	for _, testcase := range []Testcase[float64]{
		{Input: "0", IsT: true, Expected: 0},
		{Input: "1", IsT: true, Expected: 1},
		{Input: "1.1", IsT: true, Expected: 1.1},
		{Input: "0.1", IsT: true, Expected: 0.1},
		{Input: "011", IsT: true, Expected: 11},
		{Input: "0b11", IsT: false, Expected: 0},
		{Input: "0x11", IsT: false, Expected: 0},
	} {
		require.Equal(t, testcase.IsT, strutils.IsFloat64(testcase.Input), testcase.Input)
		require.Equal(t, testcase.Expected, strutils.ToFloat64(testcase.Input), testcase.Input)
	}
}

func TestToBool(t *testing.T) {
	for _, testcase := range []Testcase[bool]{
		{Input: "true", IsT: true, Expected: true},
		{Input: "True", IsT: true, Expected: true},
		{Input: "TRUE", IsT: true, Expected: true},
		{Input: "false", IsT: true, Expected: false},
		{Input: "False", IsT: true, Expected: false},
		{Input: "FALSE", IsT: true, Expected: false},
		{Input: "0", IsT: false, Expected: false},
		{Input: "1", IsT: false, Expected: false},
		{Input: "1.1", IsT: false, Expected: false},
		{Input: "0.1", IsT: false, Expected: false},
		{Input: "011", IsT: false, Expected: false},
		{Input: "0b11", IsT: false, Expected: false},
		{Input: "0x11", IsT: false, Expected: false},
	} {
		require.Equal(t, testcase.IsT, strutils.IsBool(testcase.Input), testcase.Input)
		require.Equal(t, testcase.Expected, strutils.ToBool(testcase.Input), testcase.Input)
	}
}
