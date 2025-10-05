package maputils

import (
	"errors"
	"fmt"

	"github.com/cqroot/minop/pkg/utils/strutils"
)

var (
	ErrKeyNotFound = errors.New("key not found in map")
	ErrValueType   = errors.New("error value type in map")
)

func GetString(strMap map[string]string, key string) (string, error) {
	value, ok := strMap[key]
	if !ok {
		return "", fmt.Errorf("%w: %s (%+v)", ErrKeyNotFound, key, strMap)
	}
	return value, nil
}

func GetStringOrDefault(strMap map[string]string, key string, def string) string {
	value, err := GetString(strMap, key)
	if err != nil {
		return def
	}
	return value
}

func GetBool(strMap map[string]string, key string) (bool, error) {
	value, ok := strMap[key]
	if !ok {
		return false, fmt.Errorf("%w: %s (%+v)", ErrKeyNotFound, key, strMap)
	}
	if !strutils.IsBool(value) {
		return false, fmt.Errorf("%w: bool", ErrValueType)
	}
	return strutils.ToBool(value), nil
}

func GetBoolOrDefault(strMap map[string]string, key string, def bool) bool {
	value, err := GetBool(strMap, key)
	if err != nil {
		return def
	}
	return value
}
