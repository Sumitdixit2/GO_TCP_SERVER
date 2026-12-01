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
	fmt.Println("method from struct is: ", r.Method)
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

}
