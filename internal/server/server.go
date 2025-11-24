package server

import (
	"errors"
	"fmt"
	"httpg/internal/http"
	"io"
	"log/slog"
	"net"
)

type Server struct {
	Addr string
	Port int
}

func DefaultServer() *Server {
	return &Server{
		Addr: "127.0.0.1",
		Port: 8080,
	}
}

func (s *Server) ListenAndServe() error {
	addr := fmt.Sprintf("%s:%d", s.Addr, s.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	slog.Info("Listening on", "addr", addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			slog.Error("Failed to accept connection", "err", err)
			continue
		}

		go handleConnection(conn)
	}

}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		if err == io.EOF {
			slog.Info("Connection closed")
			return
		}
		slog.Error("Failed to read", "err", err)
	}

	req, err := http.ParseRequest(buf[:n], n)
	var status http.Status
	if err != nil {
		slog.Error("Failed to parse request", "err", err)
		if errors.Is(err, http.ErrInvalidHttpMethod) {
			status = http.StatusCodes[500]
		} else if errors.Is(err, http.ErrNotSupportedHttpVersion) {
			status = http.StatusCodes[505]
		} else if errors.Is(err, http.ErrInvalidRequest) {
			status = http.StatusCodes[400]
		} else {
			status = http.StatusCodes[500]
		}
	} else {
		status = http.StatusCodes[200]
	}

	req.Dump()
	res := http.NewResponse(req.Version, status)
	_, err = conn.Write([]byte(res.StatusLine))
	if err != nil {
		slog.Error("Failed to write response", "err", err)
		return
	}
}
