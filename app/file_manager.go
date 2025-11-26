package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

func writeFile(fileContent string, directory string, file string) {
	path := filepath.Join(directory, file)
	newFile, err := os.Create(path)
	if err != nil {
		panic(err)
	}

	defer newFile.Close()
	trimmedContent := strings.Trim(fileContent, "\x00")
	_, err = newFile.WriteString(trimmedContent)
	if err != nil {
		panic(err)
	}

	newFile.Sync()
}
