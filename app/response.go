package main

import (
	"fmt"
	"strings"
)

type StatusCode int

const (
	StatusOK       StatusCode = 200
	StatusCreated  StatusCode = 201
	StatusNotFound StatusCode = 404
)

func (s StatusCode) Label() string {
	switch s {
	case StatusOK:
		return "OK"
	case StatusCreated:
		return "Created"
	case StatusNotFound:
		return "Not Found"
	default:
		return "Unknown"
	}
}

func (s StatusCode) Response(headers map[string]string, body string) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n", s, s.Label()))

	for key, value := range headers {
		builder.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	builder.WriteString("\r\n")

	if body != "" {
		builder.WriteString(body)
	}
	return builder.String()
}

func (s StatusCode) ResponseNoBody(headers map[string]string) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n", s, s.Label()))

	for key, value := range headers {
		builder.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	builder.WriteString("\r\n")

	return builder.String()
}

func (s StatusCode) ShortResponse() string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n\r\n", s, s.Label()))

	return builder.String()
}
