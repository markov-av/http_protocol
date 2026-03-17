package main

import (
	"fmt"
	"log"
	"net"

	r "myhttp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("error", "error", err)
	}
	conn, err := listener.Accept()
	if err != nil {
		log.Fatal("error", "error", err)
	}
	req, err := r.RequestFromReader(conn)
	if err != nil {
		log.Fatal("error", err)
		conn.Close()
	}
	fmt.Printf("Request line:\n- Method: %s\n- Target: %s\n- Version: %s\nHeaders:",
		req.RequestLine.Method,
		req.RequestLine.RequestTarget,
		req.RequestLine.HttpVersion,
	)

	for k, v := range req.Headers {
		fmt.Printf("- %s: %s\n", k, v)
	}
	fmt.Printf("Body:\n%s", req.Body)
	conn.Close()
}
