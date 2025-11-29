package main

import (
	"flag"
	"fmt"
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
