package main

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
	encoding := r.Headers["Accept-Encoding"]
	if isValidEncoding(encoding) {
		return encoding, true
	}
	return "", false
}
