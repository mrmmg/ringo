package baresip

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/example/softphone/internal/engine"
)

func TestAccountString(t *testing.T) {
	got := AccountString(engine.AccountConfig{Username: "102", Domain: "pbx.local", Port: 5060, Transport: "UDP"}, "p@ss")
	want := "<sip:102@pbx.local:5060;transport=udp>;auth_pass=p%40ss;regint=300"
	if got != want {
		t.Fatalf("got %s", got)
	}
}

func TestMapEvent(t *testing.T) {
	ev, ok := MapEvent(Event{Type: "CALL_CLOSED", ID: "x", Param: "486 Busy Here"}, "a")
	if !ok || ev.Kind != engine.EvCallClosed || ev.Code != 486 {
		t.Fatalf("%+v", ev)
	}
	if _, ok := MapEvent(Event{Type: "SOMETHING_ELSE"}, "a"); ok {
		t.Fatal("unknown events must be ignored")
	}
}

// fake ctrl_tcp server: answers every command ok and pushes one event.
func TestEngineAgainstFakeServer(t *testing.T) {
	srv, cl := net.Pipe()
	got := make(chan map[string]string, 4)
	go func() {
		r := bufio.NewReader(srv)
		for {
			f, err := ReadNetstring(r)
			if err != nil {
				return
			}
			var m map[string]string
			_ = json.Unmarshal(f, &m)
			got <- m
			resp, _ := json.Marshal(map[string]any{"response": true, "ok": true, "data": "", "token": m["token"]})
			_ = WriteNetstring(srv, resp)
			ev, _ := json.Marshal(map[string]any{"event": true, "type": "CALL_INCOMING", "id": "c1", "peeruri": "sip:104@pbx"})
			_ = WriteNetstring(srv, ev)
		}
	}()
	e := New(func(context.Context) (*Client, error) { return NewClient(cl), nil }, nil)
	events, cancel := e.Subscribe()
	defer cancel()
	ctx, cc := context.WithTimeout(context.Background(), 2*time.Second)
	defer cc()
	if err := e.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Dial(ctx, "a", "sip:104@pbx"); err != nil {
		t.Fatal(err)
	}
	if m := <-got; m["command"] != "dial" || m["params"] != "sip:104@pbx" {
		t.Fatalf("%v", m)
	}
	select {
	case ev := <-events:
		if ev.Kind != engine.EvCallIncoming || ev.Call != "c1" {
			t.Fatalf("%+v", ev)
		}
	case <-ctx.Done():
		t.Fatal("no event")
	}
}
