package handler

import (
	httpparser "tcp-server/server/http_parser"
)

func Handler(r *httpparser.Request) httpparser.Res {
	res := httpparser.Res{}
	body := "<h1>Hello from my TCP server!</h1>"
	data := []byte(body)

	res = httpparser.Res{
		Version:      r.Version,
		StatusCode:   200,
		ReasonPhrase: "OK",
		Headers: httpparser.HTTPHeaders{
			Host:          "localhost:8080",
			UserAgent:     "go",
			Accept:        "text/html",
			ContentType:   "text/html",
			ContentLength: 37,
		},
		Body: data,
	}

	return res
}
