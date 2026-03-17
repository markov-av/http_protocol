package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"myhttp/internal/request"
	"myhttp/internal/response"
	"myhttp/internal/server"
)

const port = 42069

var Response200 = []byte(
	`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)

var Response400 = []byte(
	`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)

var Response500 = []byte(
	`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)

func main() {

	server, err := server.Serve(port, func(res *response.Writer, req *request.Request) {
		var body []byte
		var status response.StatusCode
		switch req.RequestLine.RequestTarget {
		case "/yourproblem":
			status = response.BadRequest
			body = Response400
		case "/myproblem":
			status = response.InternalServerError
			body = Response500
		case "/video":
			f, err := os.ReadFile("assets/vim.mp4")
			if err != nil {
				fmt.Println(err)
				status = response.InternalServerError
				body = Response500
			}
			headers := response.GetDefaultHeaders(len(body))
			headers.Replace("content-type", "video/mp4")
			headers.Replace("content-length", fmt.Sprintf("%d", len(f)))
			res.WriteStatusLine(response.OK)
			res.WriteHeaders(headers)
			res.WriteBody(f)
			return
		default:
			target := req.RequestLine.RequestTarget
			if strings.HasPrefix(target, "/httpbin/") {
				hasTrailer := false
				var path string
				headers := response.GetDefaultHeaders(0)
				switch strings.TrimPrefix(target, "/httpbin/") {
				case "html":
					hasTrailer = true
					headers.Replace("content-type", " text/html")
					headers.Delete("Content-Length")
					headers.Set("Transfer-Encoding", "chunked")
					headers.Set("Trailer", "X-Content-SHA256")
					headers.Set("Trailer", "X-Content-Length")
					path = "https://httpbin.org/html"
				default:
					headers.Replace("content-type", " text/plain")
					headers.Delete("Content-Length")
					headers.Set("Transfer-Encoding", "chunked")
					path = "https://httpbin.org/" + strings.TrimPrefix(target, "/httpbin/")
				}

				req, err := http.Get(path)
				if err != nil {
					status = response.InternalServerError
					body = Response500
					break
				}
				res.WriteStatusLine(response.OK)
				res.WriteHeaders(headers)
				fullBody := []byte{}
				data := make([]byte, 32)

				for {
					n, err := req.Body.Read(data)
					if err != nil {
						break
					}
					res.WriteBody([]byte(fmt.Sprintf("%x\r\n", n)))
					if hasTrailer {
						fullBody = append(fullBody, data[:n]...)
					}
					res.WriteBody(data[:n])
					res.WriteBody([]byte("\r\n"))
				}
				res.Write([]byte("0\r\n"))
				if hasTrailer {
					headers = response.GetDefaultHeaders(0)
					hasSum := sha256.Sum256(fullBody)
					headers.Set("X-Content-SHA256", fmt.Sprintf("%x", hasSum))
					headers.Set("X-Content-Length", fmt.Sprintf("%d", len(fullBody)))
					res.WriteHeaders(headers)
				}
				res.Write([]byte("\r\n"))

				return

			} else {
				status = response.OK
				body = Response200
			}
		}

		headers := response.GetDefaultHeaders(len(body))
		res.WriteStatusLine(status)
		res.WriteHeaders(headers)
		res.WriteBody(body)
	})
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
