package main

import (
	"strconv"
)

func (r *HTTPRequest) TextPlainHeaders(contentLen int) map[string]string {
	headers := map[string]string{
		"Content-Type":   "text/plain",
		"Content-Length": strconv.Itoa(contentLen),
	}

	encoding, isValid := r.ValidEncoding()

	if isValid {
		headers["Content-Encoding"] = encoding
	}

	if r.Headers["Connection"] == "close" {
		headers["Connection"] = "close"
	}

	return headers
}

func (r *HTTPRequest) OctetStreamHeaders(fileLen int) map[string]string {
	headers := map[string]string{
		"Content-Type":   "application/octet-stream",
		"Content-Length": strconv.Itoa(fileLen),
	}

	encoding, isValid := r.ValidEncoding()

	if isValid {
		headers["Content-Encoding"] = encoding
	}

	if r.Headers["Connection"] == "close" {
		headers["Connection"] = "close"
	}

	return headers
}
