package main

import (
	"bytes"
	"compress/gzip"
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

	result := strings.Join(validEncoders, ", ")

	return result, true
}

func encodeGZIP(content string) ([]byte, error) {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, err := w.Write([]byte(content))
	if err != nil {
		return nil, err
	}

	err = w.Close()
	if err != nil {
		return nil, err
	}

	return b.Bytes(), nil
}
