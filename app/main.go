package main

import (
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	defer l.Close()

	fmt.Println("Server is listening on port 4221")

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)
	_, err := conn.Read(buf)
	if err != nil {
		return
	}

	httpRequest := getHTTPRequest(buf)
	response := handleRequest(httpRequest)
	_, err = conn.Write([]byte(response))
	if err != nil {
		return
	}
}

func handleRequest(request HTTPRequest) string {
	var response string

	mainPath := request.Path[0]

	switch mainPath {
	case "/":
		response = "HTTP/1.1 200 OK\r\n\r\n"
	case "/echo":
		content := request.Path[1]
		response = Echo(content)
	case "/user-agent":
		response = UserAgent(request.Headers["User-Agent"])
	default:
		response = "HTTP/1.1 404 Not Found\r\n\r\n"

	}
	return response
}

func Echo(content string) string {
	trimmedContent := strings.TrimLeft(content, `/`)
	contentLen := len(trimmedContent)
	response := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", contentLen, trimmedContent)

	return response
}

func UserAgent(userAgent string) string {
	contentLen := len(userAgent)
	response := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", contentLen, userAgent)
	return response
}
