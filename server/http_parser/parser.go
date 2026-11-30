package httpparser

import (
	"bytes"
	"fmt"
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

func (r *Request) checkReq() (string, bool) {
	if r.Method != "POST" || r.Method != "GET" || r.Method != "PUT" || r.Method != "PATCH" || r.Method != "DELETE" {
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

func Parser(data []byte) {
	headerEnd := bytes.Index(data, []byte("\r\n\r\n")) requestlineend := bytes.Index(data, []byte("\r\n"))
	requestline := string(data[:requestlineend])
	bodystart := headerEnd + 4

	parts := strings.SplitN(requestline, " ", 3)
	method := parts[0]
	path := parts[1]
	version := parts[2]
	headers := string(data[requestlineend:headerEnd])

	headerparts := strings.SplitN(headers, "\r\n", 5)
	num, err := strconv.Atoi(headerparts[4])

	if err != nil {
		fmt.Println("shitt an error: ", err)
	}

	heads := HTTPHeaders{
		Host:          headerparts[0],
		UserAgent:     headerparts[1],
		Accept:        headerparts[2],
		ContentType:   headerparts[3],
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

}
