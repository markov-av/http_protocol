package response

import (
	"errors"
	"fmt"
	"io"

	"myhttp/internal/headers"
)

type StatusCode int

const (
	OK                  StatusCode = 200
	BadRequest          StatusCode = 400
	InternalServerError StatusCode = 500
)

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h["content-length"] = fmt.Sprintf("%d", contentLen)
	h["connection"] = "close"
	h["content-type"] = "text/html"
	return h
}

type Writer struct {
	io.Writer
}

func NewWriter(conn io.Writer) *Writer {
	return &Writer{conn}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	switch statusCode {
	case OK:
		w.Write([]byte("HTTP/1.1 200 OK\r\n"))
	case BadRequest:
		w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
	case InternalServerError:
		w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
	default:
		return errors.New("unknown status code")
	}
	return nil
}
func (w *Writer) WriteHeaders(headers headers.Headers) error {
	for k, v := range headers {
		// TODO: Use fmt.Fprintf(...) instead of Write([]byte(fmt.Sprintf(...)))QF1012
		if _, err := w.Write([]byte(fmt.Sprintf("%s: %s\r\n", k, v))); err != nil {
			return err
		}
	}
	_, err := w.Write([]byte("\r\n"))
	return err
}
func (w *Writer) WriteBody(p []byte) (int, error) {
	return w.Write(p)
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	return w.Write(p)
}
func (w *Writer) WriteChunkedBodyDone() (int, error) {
	return 0, nil
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	return nil
}
