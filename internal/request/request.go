package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"myhttp/internal/headers"
	"strconv"
	"unicode"
)

var NEW_LINE_SYMBOL = []byte("\r\n")

type parseState string

const (
	parseInitialize parseState = "init"
	parseHeaders    parseState = "headers"
	parseBody       parseState = "body"
	parseDone       parseState = "done"
	parseFail       parseState = "fail"
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	state       parseState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func NewRequest() *Request {
	return &Request{state: parseInitialize, Headers: headers.NewHeaders()}
}

func parseSingle(streamData []byte, requestLine *RequestLine) (int, parseState, error) {
	idx := bytes.Index(streamData, NEW_LINE_SYMBOL)
	if idx == -1 {
		return 0, parseInitialize, nil
	}
	if idx == 0 {
		return idx + 2, parseHeaders, nil
	}

	//request-line   = method SP request-target SP HTTP-version
	line := bytes.Split(streamData[:idx], []byte(" "))
	if len(line) < 3 {
		return idx, parseInitialize, nil // errors.New("request-line hasn't had reqiure fields")
	}
	method := string(line[0])
	for _, char := range method {
		if !unicode.IsUpper(char) {
			return idx, parseFail, errors.New("method is unknow")
		}
	}
	requestLine.Method = string(method)
	requestLine.RequestTarget = string(line[1])

	version := line[2]
	if string(version) != "HTTP/1.1" {
		return idx, parseInitialize, errors.New("unsupported protocol version")
	}
	requestLine.HttpVersion = "1.1"
	return idx + 2, parseHeaders, nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for !r.done() {
		switch r.state {
		case parseInitialize:
			n, status, err := parseSingle(data[totalBytesParsed:], &r.RequestLine)
			if err != nil {
				return totalBytesParsed, err
			}
			if n == 0 {
				return totalBytesParsed, nil
			}
			r.state = status
			totalBytesParsed += n
		case parseHeaders:
			n, status, err := r.Headers.Parse(data[totalBytesParsed:])
			if err != nil {
				return totalBytesParsed, err
			}
			if status {
				if _, ok := r.Headers.Get("content-length"); ok {
					r.state = parseBody
				} else {
					r.state = parseDone
				}
			}
			if n == 0 {
				return totalBytesParsed, nil
			}
			totalBytesParsed += n
		case parseBody:
			// TODO: make a method that return int for lenght withot multiple 'toInt' casting
			contentLengthStr, ok := r.Headers.Get("content-length")
			if !ok {
				return totalBytesParsed, nil
			}
			contentLength, err := strconv.ParseInt(contentLengthStr, 10, 0)
			if err != nil {
				return totalBytesParsed, err
			}
			r.Body = append(r.Body, data[totalBytesParsed:]...)
			totalBytesParsed += len(data[totalBytesParsed:])

			if len(r.Body) > int(contentLength) {
				return totalBytesParsed, errors.New("Content-Length is smaller than request body")
			} else if len(r.Body) < int(contentLength) {
				return totalBytesParsed, nil
			}
			r.state = parseDone
		default:
			return totalBytesParsed, errors.New("smt gone wrong")
		}
	}
	return totalBytesParsed, nil
}

func (r *Request) done() bool {
	return r.state == parseDone
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := NewRequest()
	buf := make([]byte, 8)
	readToIndex := 0
	parseToIndex := 0

	for !request.done() {
		if readToIndex == len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		n, err := reader.Read(buf[readToIndex:])
		if err != nil && err != io.EOF {
			return nil, err
		}
		readToIndex += n

		n, parseErr := request.parse(buf[parseToIndex:readToIndex])
		if parseErr != nil {
			return nil, parseErr
		}

		parseToIndex += n

		if err == io.EOF && request.state == parseBody {
			contentLengthStr, _ := request.Headers.Get("content-length")
			contentLength, _ := strconv.ParseInt(contentLengthStr, 10, 0)
			return nil, fmt.Errorf("unexpected EOF: body incomplete (%d/%d bytes)",
				len(request.Body), contentLength)
		}

		// Если ничего не распарсили — читаем ещё
		if n == 0 {
			continue
		}

		// Сдвигаем непрочитанные данные в начало буфера
		copy(buf, buf[parseToIndex:readToIndex])
		readToIndex -= parseToIndex
		parseToIndex = 0
	}

	return request, nil
}
