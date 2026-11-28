package main

import "testing"

// Click-to-dial: whatever a browser or a script hands us must end up as a
// dialable number, and nothing else may be dialed.
func TestDialTarget(t *testing.T) {
	cases := map[string]string{
		"tel:101":                 "101",
		"TEL:+98912****567":       "+98912****567",
		"tel:+98912****567;ext=4": "+98912****567",
		"tel:%2B989121234567":     "+989121234567",
		"sip:101@pbx.example.com": "101",
		"ringo://dial?number=104": "104",
		"ringo://104":             "104",
		"--dial=105":              "105",
		"tel:۱۰۶":                 "106",
		"--autostart":             "",
		"":                        "",
		"not-a-link":              "",
	}
	for in, want := range cases {
		if got := dialTarget([]string{"--autostart", in}); got != want {
			t.Errorf("dialTarget(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDialTargetSipDropsHost(t *testing.T) {
	cases := map[string]string{
		"sip:101@192.168.1.5":                        "101",
		"sip:101@pbx.example.com:5060":               "101",
		"sip:ali@10.0.0.2;transport=udp":             "",
		"sip:+98211234@trunk.example.com;user=phone": "+98211234",
	}
	for in, want := range cases {
		if got := dialTarget([]string{in}); got != want {
			t.Errorf("dialTarget(%q) = %q, want %q", in, got, want)
		}
	}
}
