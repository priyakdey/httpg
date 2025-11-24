package http

import "errors"

var ErrInvalidHttpMethod = errors.New("invalid HTTP method")
var ErrNotSupportedHttpVersion = errors.New("invalid HTTP Version. only HTTP/1.1 is supported")
var ErrInvalidRequest = errors.New("could not parse request. invalid HTTP header")
