package main

import (
	"fmt"
	"strings"
)

type StatusCode int

const (
	StatusOK          StatusCode = 200
	StatusCreated     StatusCode = 201
	StatusNotFound    StatusCode = 404
	StatusServerError StatusCode = 500
)

func (s StatusCode) Label() string {
	switch s {
	case StatusOK:
		return "OK"
	case StatusCreated:
		return "Created"
	case StatusNotFound:
		return "Not Found"
	case StatusServerError:
		return "Internal Server Error"
	default:
		return "Unknown"
	}
}

func (s StatusCode) Response(headers map[string]string, body []byte) []byte {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n", s, s.Label()))

	for key, value := range headers {
		builder.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	builder.WriteString("\r\n")

	response := append([]byte(builder.String()), body...)

	return response
}

func (s StatusCode) ResponseNoBody(headers map[string]string) []byte {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n", s, s.Label()))

	for key, value := range headers {
		builder.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	builder.WriteString("\r\n")

	response := []byte(builder.String())
	return response
}

func (s StatusCode) ShortResponse() []byte {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n\r\n", s, s.Label()))

	response := []byte(builder.String())
	return response
}
