package ipc

import (
	"encoding/json"
	"testing"
)

func TestEncodeDecodeRequest(t *testing.T) {
	cases := []Request{
		{Action: ActionStatus},
		{Action: ActionConfig},
		{Action: ActionFiles},
		{Action: ActionLogs, Lines: 50},
		{Action: ActionPing},
	}
	for _, want := range cases {
		got, err := DecodeRequest(EncodeRequest(want))
		if err != nil {
			t.Fatalf("DecodeRequest(%q): %v", want.Action, err)
		}
		if got.Action != want.Action || got.Lines != want.Lines {
			t.Errorf("roundtrip mismatch: got %+v want %+v", got, want)
		}
	}
}

func TestDecodeRequestRejectsUnknownAction(t *testing.T) {
	raw := EncodeRequest(Request{Action: Action("meltdown")})
	if _, err := DecodeRequest(raw); err == nil {
		t.Fatal("expected error for unknown action, got nil")
	}
}

func TestDecodeRequestRejectsGarbage(t *testing.T) {
	if _, err := DecodeRequest([]byte("not json\n")); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestResponses(t *testing.T) {
	ok := OKResponse(map[string]string{"pong": "ok"})
	if !ok.OK || ok.Data == "" || ok.Error != "" {
		t.Fatalf("bad OK response: %+v", ok)
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(ok.Data), &m); err != nil || m["pong"] != "ok" {
		t.Fatalf("OK data not valid JSON roundtrip: %v", err)
	}

	resp, err := DecodeResponse(EncodeResponse(ok))
	if err != nil {
		t.Fatalf("DecodeResponse: %v", err)
	}
	if !resp.OK || resp.Data != ok.Data {
		t.Errorf("response roundtrip mismatch: %+v", resp)
	}
}
