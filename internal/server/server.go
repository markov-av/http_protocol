package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"myhttp/internal/request"
	r "myhttp/internal/request"
	"myhttp/internal/response"
)

type Server struct {
	listener  net.Listener
	handler   Handler
	isRunning *atomic.Bool
}
type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, req *request.Request)

func (s *Server) Close() error {
	s.isRunning.Store(false)
	if err := s.listener.Close(); err != nil {
		return err
	}
	return nil
}
func (s *Server) listen() {
	defer s.listener.Close()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Fatalf("Error starting new connetion: %v", err)
			s.isRunning.Store(false)
			break
		}
		if !s.isRunning.Load() {
			break
		}
		go s.handle(conn)
	}
}
func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	resWriter := response.NewWriter(conn)
	req, err := r.RequestFromReader(conn)

	if err != nil {
		resWriter.WriteStatusLine(response.InternalServerError)
		resWriter.WriteHeaders(response.GetDefaultHeaders(0))
		return
	}

	s.handler(resWriter, req)
}
func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	flag := atomic.Bool{}
	flag.Store(true)
	s := &Server{listener: listener, handler: handler, isRunning: &flag}
	go s.listen()
	return s, nil
}
