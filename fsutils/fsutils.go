package fsutils

import "os"

func IsFileExists(filePath string) bool {
	info, err := os.Stat(filePath)
	if err != nil {
		return false
	}

	if info.IsDir() {
		return false
	}

	return true
}
