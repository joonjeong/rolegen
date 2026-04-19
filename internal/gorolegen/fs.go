package gorolegen

import (
	"os"
	"path/filepath"
)

func readTextFile(filePath string) (string, error) {
	contents, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	return string(contents), nil
}

func writeTextFile(filePath string, contents string) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return err
	}

	return os.WriteFile(filePath, []byte(contents), 0o644)
}
