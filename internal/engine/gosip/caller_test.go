package gosip

import (
	"testing"

	"github.com/emiago/sipgo/sip"
)

// The provider's phonebook shows up as a display name; P-Asserted-Identity is
// the trusted copy, From is the fallback.
func TestCallerName(t *testing.T) {
	req := sip.NewRequest(sip.INVITE, sip.Uri{Scheme: "sip", User: "300", Host: "127.0.0.1"})
	from := &sip.FromHeader{DisplayName: "PBX desk", Address: sip.Uri{Scheme: "sip", User: "301", Host: "127.0.0.1"}}
	req.AppendHeader(from)

	if got := callerName(req); got != "PBX desk" {
		t.Fatalf("From display name: got %q", got)
	}

	req.AppendHeader(sip.NewHeader("P-Asserted-Identity", `"Ali Rezaei" <sip:+989121234567@trunk.example.com>;tag=abc`))
	if got := callerName(req); got != "Ali Rezaei" {
		t.Fatalf("P-Asserted-Identity should win: got %q", got)
	}

	// A bare URI carries no name: fall back to the From display name.
	req.RemoveHeader("P-Asserted-Identity")
	req.AppendHeader(sip.NewHeader("P-Asserted-Identity", "<sip:+989121234567@trunk.example.com>"))
	if got := callerName(req); got != "PBX desk" {
		t.Fatalf("bare URI should fall back: got %q", got)
	}
}

func TestCallerNameWithoutHeaders(t *testing.T) {
	req := sip.NewRequest(sip.OPTIONS, sip.Uri{Scheme: "sip", User: "300", Host: "127.0.0.1"})
	if got := callerName(req); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestNameOf(t *testing.T) {
	for in, want := range map[string]string{
		`"Ali Rezaei" <sip:1@h>;tag=x`: "Ali Rezaei",
		`Ali <sip:1@h>`:                "Ali",
		`<sip:1@h>`:                    "",
		`sip:1@h`:                      "",
		``:                             "",
	} {
		if got := nameOf(in); got != want {
			t.Errorf("nameOf(%q) = %q, want %q", in, got, want)
		}
	}
}
