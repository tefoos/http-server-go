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

		handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)
	_, err := conn.Read(buf)
	if err != nil {
		return
	}

	request := string(buf)
	tokens := getTokens(request)
	response := handlePath(tokens[1])
	_, err = conn.Write([]byte(response))
	if err != nil {
		return
	}
}

func getTokens(request string) []string {
	tokens := strings.Fields(request)

	return tokens
}

func handlePath(path string) string {
	if path == "/" {
		return "HTTP/1.1 200 OK\r\n\r\n"
	}

	parts := strings.Split(path, "/")[1:]
	if parts[0] == "echo" {
		content := parts[1]
		contentlen := len(content)
		response := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", contentlen, content)
		return response
	}

	return "HTTP/1.1 404 Not Found\r\n\r\n"
}
