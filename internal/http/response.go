package http

import "fmt"

type Response struct {
	StatusLine string
	Data       []byte
}

func NewResponse(version string, status Status) *Response {
	sl := fmt.Sprintf("%s %d %s\r\n", version, status.Code, status.Message)
	return &Response{
		StatusLine: sl,
	}
}
