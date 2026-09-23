// Package ipc implements the local communication between the Windows
// Service (agent) and the Desktop application over a Windows Named Pipe.
//
// Named Pipes were chosen over HTTP localhost (see tasks/03):
//   - No network exposure: the pipe is not reachable from other machines or
//     processes, so there is no port to bind, no firewall rule and nothing to
//     defend against remote callers.
//   - Default security: pipe ACLs can restrict access to the local user
//     (and SYSTEM), unlike a localhost HTTP server which is visible to any
//     process on the host.
//   - Indirection-free: the Desktop talks directly to the running service
//     instance without a TCP loopback stack.
//   - Windows-native: the SCM service and the desktop UI both run on the same
//     Windows host; Named Pipes are the standard local IPC mechanism there.
package ipc

import (
	"encoding/json"
	"fmt"
)

// PipeName is the Named Pipe address, following the value approved in Fase 1.
const PipeName = `\\.\pipe\quintatimer-uploader`

// Protocol version used between Desktop and Service. Bump on breaking changes.
const ProtocolVersion = 1

// Action identifies a request the Desktop sends to the Service.
// The SCM control actions (start/stop/restart/status) belong to the Windows
// Service Control Manager and are deliberately NOT part of the protocol:
// the Desktop drives the service through the SCM APIs, never through the pipe.
type Action string

const (
	ActionStatus Action = "status" // service status + file counts
	ActionConfig Action = "config" // current configuration
	ActionFiles  Action = "files"  // per-file states
	ActionLogs   Action = "logs"   // tail of the service log
	ActionPing   Action = "ping"   // liveness check
)

// Request is a single client -> server message.
type Request struct {
	Action Action `json:"action"`
	// Logs request: number of last lines to return.
	Lines int `json:"lines,omitempty"`
}

// Response is a single server -> client message.
// Exactly one of Data or Error is set when OK is respected.
type Response struct {
	OK    bool   `json:"ok"`
	Data  string `json:"data,omitempty"` // raw JSON payload
	Error string `json:"error,omitempty"`
}

// EncodeRequest serializes a request to a single JSON line (newline-terminated).
func EncodeRequest(req Request) []byte {
	b, _ := json.Marshal(req)
	return append(b, '\n')
}

// DecodeRequest parses a client request line.
func DecodeRequest(line []byte) (Request, error) {
	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		return req, fmt.Errorf("decode request: %w", err)
	}
	switch req.Action {
	case ActionStatus, ActionConfig, ActionFiles, ActionLogs, ActionPing:
		return req, nil
	default:
		return req, fmt.Errorf("unknown action %q", req.Action)
	}
}

// EncodeResponse serializes a response to a single JSON line.
func EncodeResponse(resp Response) []byte {
	b, _ := json.Marshal(resp)
	return append(b, '\n')
}

// DecodeResponse parses a server response line.
func DecodeResponse(line []byte) (Response, error) {
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return resp, fmt.Errorf("decode response: %w", err)
	}
	return resp, nil
}

// OKResponse builds a success response whose Data is the JSON of helper.
func OKResponse(helper any) Response {
	raw, _ := json.Marshal(helper)
	return Response{OK: true, Data: string(raw)}
}

// ErrorResponse builds a failure response.
func ErrorResponse(err error) Response {
	return Response{OK: false, Error: err.Error()}
}
