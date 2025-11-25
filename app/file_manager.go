package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func readFile(file string, directory string) (string, error) {
	path := filepath.Join(directory, file)
	r, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("file not found")
	}
	fileContent := string(r)

	return fileContent, nil
}
