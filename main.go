package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
)

var endpoints *Endpoints

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	defer listener.Close()
	log.Println("Server listening on :8080")

	endpoints = NewEndpoints()
	registerEndpoints(endpoints)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	request, err := http.ReadRequest(bufio.NewReader(conn))
	if err != nil {
		if err != io.EOF {
			log.Printf("Failed to read request: %v", err) // only log real errors
		}
		return
	}

	log.Printf("Request: %s %s\n", request.Method, request.URL.Path)
	requestHandler(conn, request)
}

func requestHandler(conn net.Conn, request *http.Request) {
	methodToHandlerMap := endpoints.endpointsMap[request.URL.Path]
	if methodToHandlerMap == nil {
		writeResponse(conn, NotFound, "")
		return
	}

	handler := methodToHandlerMap[HttpMethod(request.Method)]
	if handler == nil {
		writeResponse(conn, MethodNotAllowed, "")
		return
	}

	statusCode, body := handler(request)
	writeResponse(conn, statusCode, body)
}

func writeResponse(conn net.Conn, statusCode StatusCode, response string) {
	response += "\r\n"
	conn.Write([]byte("HTTP/1.1 " + string(statusCode) + "\r\n"))
	conn.Write([]byte("Content-Length: " + fmt.Sprint(len(response)) + "\r\n"))
	conn.Write([]byte("Content-Type: text/plain\r\n\r\n"))
	conn.Write([]byte(response))
}
