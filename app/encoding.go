package main

import (
	"fmt"
	"strings"
)

type Encoding string

const (
	GZIP Encoding = "gzip"
)

var validEncoding = map[Encoding]bool{
	GZIP: true,
}

func isValidEncoding(e string) bool {
	return validEncoding[Encoding(e)]
}

func (r *HTTPRequest) ValidEncoding() (string, bool) {
	encoders := strings.Split(r.Headers["Accept-Encoding"], ",")
	validEncoders := []string{}

	for _, v := range encoders {
		t := strings.TrimSpace(v)
		if isValidEncoding(t) {
			validEncoders = append(validEncoders, t)
		}
	}

	if len(validEncoders) == 0 {
		return "", false
	}

	fmt.Print(validEncoders)
	result := strings.Join(validEncoders, ", ")

	return result, true
}
