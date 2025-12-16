package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
)

var directory = flag.String("directory", ".", "TBD")

func main() {
	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	flag.Parse()
	fmt.Println("directory:", *directory)

	defer func() { _ = l.Close() }()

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
	defer func() { _ = conn.Close() }()

	for {
		buf := make([]byte, 1024)
		_, err := conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				return
			}
			fmt.Println("Error reading client:", err.Error())
			os.Exit(1)
		}
		httpRequest := getHTTPRequest(buf)
		response := handleRequest(httpRequest)
		_, err = conn.Write(response)
		if err != nil {
			fmt.Println("Error writing to client:", err.Error())
			os.Exit(1)
		}

		if httpRequest.Headers["Connection"] == "close" {
			break
		}
	}
}

func handleRequest(request HTTPRequest) []byte {
	var response []byte

	mainPath := request.Path[0]

	switch mainPath {
	case "/":
		response = StatusOK.ShortResponse()
	case "/echo":
		response = request.Echo()
	case "/user-agent":
		response = request.UserAgent()
	case "/files":
		response = request.Files()
	default:
		response = StatusNotFound.ShortResponse()

	}
	return response
}
