package http

import (
	"fmt"
	"strconv"
	"strings"
)

type Method string

const (
	Get     Method = "GET"
	Post    Method = "POST"
	Put     Method = "PUT"
	Patch   Method = "PATCH"
	Delete  Method = "DELETE"
	Head    Method = "HEAD"
	Options Method = "OPTIONS"
	Trace   Method = "TRACE"
)

var methodsMap = map[Method]struct{}{
	Get:     {},
	Post:    {},
	Put:     {},
	Patch:   {},
	Delete:  {},
	Head:    {},
	Options: {},
	Trace:   {},
}

type Request struct {
	Method  Method
	URL     string
	Version string

	Headers map[string][]string
	Data    []byte
}

func (r Request) Dump() {
	fmt.Printf("Method: %s\n", r.Method)
	fmt.Printf("URL: %s\n", r.URL)
	fmt.Printf("Version: %s\n", r.Version)

	fmt.Printf("Headers: \n")
	for k, v := range r.Headers {
		fmt.Printf("%s: %s\n", k, v)
	}

	fmt.Printf("Body: %s\n", r.Data)
}

func ParseRequest(buf []byte, n int) (*Request, error) {
	cursor := 0
	r, err := parseRequestLine(buf, n, &cursor)
	if err != nil {
		return nil, err
	}

	headers, err := parseHeaders(buf, n, &cursor)
	if err != nil {
		return nil, err
	}

	r.Headers = headers

	var l int
	v, isPresent := headers["Content-Length"]
	if !isPresent {
		l = n
	} else {
		_v, _ := strconv.Atoi(v[0])
		l = _v + cursor
	}

	r.Data = buf[cursor:l]

	return r, nil
}

func parseRequestLine(buf []byte, n int, cursor *int) (*Request, error) {

	// parse the method
	start := *cursor
	for *cursor < n && buf[*cursor] != 0x20 {
		*cursor++
	}

	method := string(buf[start:*cursor])

	if _, isPresent := methodsMap[Method(method)]; !isPresent {
		return nil, ErrInvalidHttpMethod
	}

	// parse the path
	*cursor++
	start = *cursor

	for *cursor < n && buf[*cursor] != 0x20 {
		*cursor++
	}

	url := string(buf[start:*cursor])

	// parse the version
	*cursor++
	start = *cursor
	for *cursor < n && buf[*cursor] != 0x0D {
		*cursor++
	}

	version := string(buf[start:*cursor])
	if version != "HTTP/1.1" {
		return nil, ErrNotSupportedHttpVersion
	}

	*cursor += 2

	return &Request{
		Method:  Method(method),
		URL:     url,
		Version: version,
	}, nil

}

func parseHeaders(buf []byte, n int, cursor *int) (map[string][]string, error) {
	if *cursor+4 >= n {
		return nil, ErrInvalidRequest
	}

	i := *cursor
	if *cursor+4 < n && buf[*cursor] == 0x0D && buf[*cursor+1] == 0x0A && buf[*cursor+2] == 0x0D && buf[*cursor+3] == 0x0D {
		*cursor++
	}

	headers := make(map[string][]string)

	for i < *cursor {
		// parse the key
		start := i
		for i < *cursor && buf[*cursor] != 0x3A {
			i++
		}
		key := strings.ToLower(string(buf[start:i]))

		i++

		// parse value
		start = i
		for i < *cursor && buf[*cursor] != 0x0D {
			i++
		}
		value := string(buf[start:i])
		value = strings.Trim(value, " ")

		if _, isPresent := headers[key]; !isPresent {
			headers[key] = make([]string, 10)
		}
		headers[key] = append(headers[key], value)
	}

	*cursor += 4

	return headers, nil
}
