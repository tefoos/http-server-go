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

func (r *HTTPRequest) Echo() []byte {
	encoding, hasEncoding := r.ValidEncoding()
	trimmedContent := strings.TrimLeft(r.Path[1], `/`)

	var (
		c   []byte
		err error
	)
	if hasEncoding && strings.Contains(encoding, "gzip") {
		c, err = encodeGZIP(trimmedContent)
		if err != nil {
			return StatusServerError.ShortResponse()
		}
	} else {
		c = []byte(trimmedContent)
	}

	return StatusOK.Response(r.TextPlainHeaders(len(c)), c)
}

func (r *HTTPRequest) UserAgent() []byte {
	userAgent := r.Headers["User-Agent"]
	encoding, hasEncoding := r.ValidEncoding()

	var (
		a   []byte
		err error
	)
	if hasEncoding && strings.Contains(encoding, "gzip") {
		a, err = encodeGZIP(userAgent)
		if err != nil {
			return StatusServerError.ShortResponse()
		}
	} else {
		a = []byte(userAgent)
	}

	return StatusOK.Response(r.TextPlainHeaders(len(a)), a)
}

func (r *HTTPRequest) Files() []byte {
	var response []byte
	switch r.Method {
	case "POST":
		response = r.PostFile()
	case "GET":
		response = r.GetFile()
	default:
		response = StatusNotFound.ShortResponse()
	}
	return response
}

func (r *HTTPRequest) PostFile() []byte {
	fileName := r.Path[1]
	content := r.Body
	writeFile(content, *directory, fileName)
	response := StatusCreated.ShortResponse()
	return response
}

func (r *HTTPRequest) GetFile() []byte {
	var (
		file []byte
		c    []byte
		err  error
	)
	encoding, hasEncoding := r.ValidEncoding()
	fileName := r.Path[1]
	file, err = readFile(fileName, *directory)
	if err != nil {
		return StatusNotFound.ShortResponse()
	}

	if hasEncoding && strings.Contains(encoding, "gzip") {
		c, err = encodeGZIP(string(file))
		if err != nil {
			return StatusServerError.ShortResponse()
		}
	} else {
		c = file
	}

	return StatusOK.Response(r.OctetStreamHeaders(len(c)), c)
}
