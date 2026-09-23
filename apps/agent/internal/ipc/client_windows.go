//go:build windows

// Client for the Named Pipe, run inside the Desktop application.
package ipc

import (
	"bufio"
	"fmt"
	"io"
	"time"

	"github.com/Microsoft/go-winio"
)

// Client talks to the running Windows Service over the Named Pipe.
type Client struct {
	timeout time.Duration
}

// NewClient returns a client with the given socket timeout.
func NewClient(timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Client{timeout: timeout}
}

// Do sends a single request and returns the decoded response.
func (c *Client) Do(req Request) (Response, error) {
	timeout := c.timeout
	conn, err := winio.DialPipe(PipeName, &timeout)
	if err != nil {
		return Response{}, fmt.Errorf("ipc: dial pipe: %w", err)
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(c.timeout))
	if _, err := conn.Write(EncodeRequest(req)); err != nil {
		return Response{}, fmt.Errorf("ipc: write request: %w", err)
	}

	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil && err != io.EOF {
		return Response{}, fmt.Errorf("ipc: read response: %w", err)
	}

	resp, err := DecodeResponse(line)
	if err != nil {
		return Response{}, err
	}
	return resp, nil
}

// Ping confirms the service is reachable.
func (c *Client) Ping() error {
	resp, err := c.Do(Request{Action: ActionPing})
	if err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("ipc: ping failed: %s", resp.Error)
	}
	return nil
}
