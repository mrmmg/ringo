//go:build integration

package gosip

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/example/softphone/internal/engine"
)

// SIP_SERVER=pbx.example.com SIP_USER=1001 SIP_PASS=... go test -tags integration -run TestRegisterPBX -v
func TestRegisterPBX(t *testing.T) {
	server, user, pass := os.Getenv("SIP_SERVER"), os.Getenv("SIP_USER"), os.Getenv("SIP_PASS")
	if server == "" || user == "" || pass == "" {
		t.Skip("SIP_* not set")
	}
	e := New()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := e.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer e.Stop(ctx)
	evs, c := e.Subscribe()
	defer c()
	err := e.Register(ctx, engine.AccountConfig{ID: "a1", Username: user, Domain: server, Port: 5060, Transport: "udp"}, pass)
	if err != nil {
		t.Fatal(err)
	}
	if ev := <-evs; ev.Kind != engine.EvRegistrationOK {
		t.Fatalf("got %+v", ev)
	}
	if err := e.Unregister(ctx, "a1"); err != nil {
		t.Fatalf("unregister: %v", err)
	}
	t.Log("registered and unregistered cleanly")
}

// Dials a number that should not exist: expects the PBX to reject it and the
// engine to report EvCallClosed with that SIP code. No phone rings.
// SIP_BAD_NUMBER overrides the default 9999999.
func TestDialUnknownNumber(t *testing.T) {
	server, user, pass := os.Getenv("SIP_SERVER"), os.Getenv("SIP_USER"), os.Getenv("SIP_PASS")
	if server == "" || user == "" || pass == "" {
		t.Skip("SIP_* not set")
	}
	num := os.Getenv("SIP_BAD_NUMBER")
	if num == "" {
		num = "9999999"
	}
	e := New()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := e.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer e.Stop(ctx)
	evs, c := e.Subscribe()
	defer c()
	if err := e.Register(ctx, engine.AccountConfig{ID: "a1", Username: user, Domain: server, Port: 5060, Transport: "udp"}, pass); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Dial(ctx, "a1", num); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case ev := <-evs:
			t.Logf("event: %s code=%d reason=%q", ev.Kind, ev.Code, ev.Reason)
			if ev.Kind == engine.EvCallEstablished {
				// The PBX connected this number: hang up at once and fail loudly.
				_ = e.Hangup(ctx, ev.Call)
				t.Fatalf("number %s is routable (call was answered); pick a number that does not exist", num)
			}
			if ev.Kind == engine.EvCallClosed {
				if ev.Code < 400 {
					t.Fatalf("expected a failure code, got %d", ev.Code)
				}
				return
			}
		case <-ctx.Done():
			t.Fatal("no EvCallClosed")
		}
	}
}

// Rings SIP_CALL_NUMBER (e.g. 111): expects 180 Ringing, then cancels after 2 s.
func TestRingExtension(t *testing.T) {
	server, user, pass, num := os.Getenv("SIP_SERVER"), os.Getenv("SIP_USER"), os.Getenv("SIP_PASS"), os.Getenv("SIP_CALL_NUMBER")
	if server == "" || user == "" || pass == "" || num == "" {
		t.Skip("SIP_* / SIP_CALL_NUMBER not set")
	}
	e := New()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := e.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer e.Stop(ctx)
	evs, c := e.Subscribe()
	defer c()
	if err := e.Register(ctx, engine.AccountConfig{ID: "a1", Username: user, Domain: server, Port: 5060, Transport: "udp"}, pass); err != nil {
		t.Fatal(err)
	}
	id, err := e.Dial(ctx, "a1", num)
	if err != nil {
		t.Fatal(err)
	}
	var ringing bool
	var hangup <-chan time.Time
	for {
		select {
		case ev := <-evs:
			t.Logf("event: %s code=%d reason=%q", ev.Kind, ev.Code, ev.Reason)
			switch ev.Kind {
			case engine.EvCallRinging:
				ringing = true
				hangup = time.After(2 * time.Second)
			case engine.EvCallEstablished:
				_ = e.Hangup(ctx, id)
				t.Fatal("call was answered unexpectedly")
			case engine.EvCallClosed:
				if !ringing {
					t.Fatalf("closed without ringing: %d %s", ev.Code, ev.Reason)
				}
				t.Logf("rang, then closed with %d", ev.Code)
				return
			}
		case <-hangup:
			hangup = nil
			if err := e.Hangup(ctx, id); err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal("timeout")
		}
	}
}
