package main

import (
	"bytes"
	"strings"
)

type HTTPRequest struct {
	Method  string
	Path    []string
	Headers map[string]string
	Body    string
}

func getHTTPRequest(request []byte) HTTPRequest {
	req := HTTPRequest{
		Headers: make(map[string]string),
	}

	lines := bytes.Split(request, []byte("\r\n"))
	if len(lines) == 0 {
		return req
	}

	parts := bytes.Split(lines[0], []byte(" "))
	if len(parts) >= 1 {
		req.Method = string(parts[0])
		req.Path = CreatePathArray(string(parts[1]))
	}

	for i := 1; i < len(lines); i++ {
		line := lines[i]

		if len(line) == 0 {
			break
		}

		headerParts := bytes.SplitN(line, []byte(":"), 2)
		if len(headerParts) == 2 {
			key := string(bytes.TrimSpace(headerParts[0]))
			value := string(bytes.TrimSpace(headerParts[1]))
			req.Headers[key] = value
		}
	}

	req.Body = string(lines[len(lines)-1])
	return req
}

func CreatePathArray(path string) []string {
	if path == "/" {
		pathArray := [1]string{"/"}
		return pathArray[:]
	}
	parts := strings.Split(path, "/")
	result := []string{}

	for _, part := range parts {
		if part != "" {
			result = append(result, "/"+part)
		}
	}

	return result
}
