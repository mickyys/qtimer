//go:build windows

// Server for the Named Pipe, run inside the Windows Service.
// Pure-Go implementation using golang.org/x/sys/windows (via go-winio),
// so it cross-compiles with CGO_ENABLED=0.
package ipc

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/Microsoft/go-winio"
)

// Handler exposes the live service data required to answer requests.
// Returning an error makes the server reply with an error response.
type Handler struct {
	Config func() (any, error)
	Status func() (any, error)
	Files  func() (any, error)
	Logs   func(lines int) (any, error)
}

// Server accepts one Named Pipe connection per Desktop request.
type Server struct {
	handler Handler
	ln      net.Listener
	wg      sync.WaitGroup
	quit    chan struct{}
	once    sync.Once
}

// NewServer returns a new server for the given handler.
func NewServer(h Handler) *Server {
	return &Server{handler: h, quit: make(chan struct{})}
}

// Start creates the Named Pipe and begins accepting connections in a goroutine.
func (s *Server) Start() error {
	ln, err := winio.ListenPipe(PipeName, &winio.PipeConfig{
		// The pipe runs inside the LocalSystem service. The default ACL for a
		// pipe created under SYSTEM only grants read access to regular users,
		// so the (non-elevated) Desktop couldn't open it. An explicit SDDL
		// grants Users read+write (GRGW), Administrators and SYSTEM full
		// control, keeping the Desktop functional in a normal session while
		// still excluding anonymous access.
		SecurityDescriptor: `D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GRGW;;;BU)`,
		InputBufferSize:    64 * 1024,
		OutputBufferSize:   64 * 1024,
	})
	if err != nil {
		return fmt.Errorf("ipc: listen pipe: %w", err)
	}
	s.ln = ln
	s.wg.Add(1)
	go s.acceptLoop()
	return nil
}

// Stop closes the pipe and waits for in-flight connections to finish.
func (s *Server) Stop() {
	s.once.Do(func() {
		close(s.quit)
		if s.ln != nil {
			s.ln.Close()
		}
	})
	s.wg.Wait()
}

func (s *Server) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
				// Transient accept error: keep serving.
				continue
			}
		}
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.handleConn(conn)
		}()
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	// Per-request session: one request, one response, then close.
	deadline := time.Now().Add(10 * time.Second)
	conn.SetDeadline(deadline)

	r := bufio.NewReader(conn)
	line, err := r.ReadBytes('\n')
	if err != nil {
		return
	}

	req, err := DecodeRequest(line)
	if err != nil {
		conn.Write(EncodeResponse(ErrorResponse(err)))
		return
	}
	s.respond(conn, req)
}

func (s *Server) respond(w net.Conn, req Request) {
	var (
		data any
		err  error
	)
	switch req.Action {
	case ActionPing:
		w.Write(EncodeResponse(OKResponse(map[string]string{"pong": "ok"})))
		return
	case ActionConfig:
		data, err = s.handler.Config()
	case ActionStatus:
		data, err = s.handler.Status()
	case ActionFiles:
		data, err = s.handler.Files()
	case ActionLogs:
		if req.Lines <= 0 {
			req.Lines = 100
		}
		data, err = s.handler.Logs(req.Lines)
	default:
		err = errors.New("ipc: unsupported action")
	}

	if err != nil {
		w.Write(EncodeResponse(ErrorResponse(err)))
		return
	}
	w.Write(EncodeResponse(OKResponse(data)))
}
