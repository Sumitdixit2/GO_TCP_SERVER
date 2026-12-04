package httpparser

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

type HTTPHeaders struct {
	Host          string
	UserAgent     string
	Accept        string
	ContentType   string
	ContentLength int
}

type Request struct {
	Method  string
	Path    string
	Version string
	Headers HTTPHeaders
	Body    []byte
}

type Res struct {
	Version      string
	StatusCode   int
	ReasonPhrase string
	Headers      HTTPHeaders
	Body         []byte
}

// get / route with a basic handler that like sends a hello request which the browser should be able to understand and Parser
// we will use proper http formating for int
// step 1 - create a route
// step 2 - attach a handler to it
// step 3 - make the handler create a proper http response
// step 4 - send the response over the conn in the form of bytes.
// and voila

func (r *Request) checkReq() (string, bool) {

	if r.Method != "POST" && r.Method != "GET" && r.Method != "PUT" && r.Method != "PATCH" && r.Method != "DELETE" {
		return "Enter a valid method", false
	}

	if r.Headers.ContentType != "application/json" {
		return "content type should be application/json", false
	}

	if r.Method == "POST" && r.Body == nil {
		return "Body is required in a post request", false
	}
	return "request is chill", true
}

func (r *Request) Handle(handler func(*Request) Res) (Res, error) {
	res := Res{}
	if r.Path == "" {
		return res, fmt.Errorf("empty path not allowed")
	}

	res = handler(r)

	fmt.Println("response from the handler is: ", res)

	return res, nil

}

func (w *Res) Send(conn net.Conn) (int, error) {
	w.Headers.ContentLength = len(w.Body)

	message := fmt.Sprintf(
		"HTTP/1.1 %d %s\r\n"+
			"Host: %s\r\n"+
			"User-Agent: %s\r\n"+
			"Accept: %s\r\n"+
			"Content-Type: %s\r\n"+
			"Content-Length: %d\r\n"+
			"\r\n"+"Body: %s",
		w.StatusCode,
		w.ReasonPhrase,
		w.Headers.Host,
		w.Headers.UserAgent,
		w.Headers.Accept,
		w.Headers.ContentType,
		w.Headers.ContentLength,
		w.Body,
	)

	n, err := io.WriteString(conn, message)
	if err != nil {
		return n, err
	}

	bodyN, err := conn.Write(w.Body)
	return n + bodyN, err
}

func Parser(data []byte) Request {
	headerEnd := bytes.Index(data, []byte("\r\n\r\n"))
	requestlineend := bytes.Index(data, []byte("\r\n"))
	requestline := string(data[:requestlineend])
	bodystart := headerEnd + 4

	parts := strings.SplitN(requestline, " ", 3)
	method := parts[0]
	path := parts[1]
	version := parts[2]
	headers := string(data[requestlineend+2 : headerEnd])

	// Content-Length: 25

	headerparts := strings.SplitN(headers, "\r\n", 5)
	cleanheaders := make([]string, len(headerparts))

	for i, header := range headerparts {
		_, after, found := strings.Cut(header, ": ")

		if found {
			cleanheaders[i] = after
		}
	}

	num, err := strconv.Atoi(cleanheaders[4])

	if err != nil {
		fmt.Println("shitt an error: ", err)
	}

	heads := HTTPHeaders{
		Host:          cleanheaders[0],
		UserAgent:     cleanheaders[1],
		Accept:        cleanheaders[2],
		ContentType:   cleanheaders[3],
		ContentLength: num,
	}

	req := Request{
		Method:  method,
		Path:    path,
		Version: version,
		Body:    data[bodystart:],
		Headers: heads,
	}

	msg, check := req.checkReq()

	fmt.Println("message is: ", msg)

	if check == false {
		fmt.Println("shit an error")
	}

	return req

}
