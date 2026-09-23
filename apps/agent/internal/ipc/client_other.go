//go:build !windows

package ipc

import (
	"errors"
	"time"
)

// Stub for non-Windows platforms: the Named Pipe client only talks to the
// Windows Service. On other OSes the Desktop has nothing to connect to.

type Client struct {
	timeout time.Duration
}

func NewClient(timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Client{timeout: timeout}
}

func (c *Client) Do(req Request) (Response, error) {
	return Response{}, errors.New("ipc: named pipe client is only supported on Windows")
}

func (c *Client) Ping() error {
	return errors.New("ipc: named pipe client is only supported on Windows")
}
