//go:build !windows

package ipc

import "errors"

// Stub for non-Windows platforms: the Named Pipe server only exists inside
// the Windows Service. On other OSes operations compile but return an error.

type Handler struct {
	Config func() (any, error)
	Status func() (any, error)
	Files  func() (any, error)
	Logs   func(lines int) (any, error)
}

type Server struct {
	handler Handler
	started bool
}

func NewServer(h Handler) *Server {
	return &Server{handler: h}
}

func (s *Server) Start() error {
	return errors.New("ipc: named pipe server is only supported on Windows")
}

func (s *Server) Stop() {}
