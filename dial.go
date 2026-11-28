package main

import (
	"net/url"
	"strings"

	"github.com/example/softphone/internal/phone"
)

// dialTarget extracts a number from a click-to-dial launch. Chrome hands a
// `tel:` link to the OS as argv (first launch) or to the running instance
// (second launch), so both paths go through here.
//
// Accepted: tel:101, tel:+98123;ext=4, sip:101@pbx, ringo://dial?number=101,
// --dial=101. Anything else returns "".
func dialTarget(args []string) string {
	for _, a := range args {
		low := strings.ToLower(a)
		switch {
		case strings.HasPrefix(low, "tel:"):
			return cleanDialTarget(a[4:])
		case strings.HasPrefix(low, "sip:"):
			// sip:101@pbx.example.com:5060 — only the user part is the number;
			// keeping the host would glue its digits onto it.
			u := a[4:]
			if i := strings.IndexByte(u, '@'); i >= 0 {
				u = u[:i]
			}
			return cleanDialTarget(u)
		case strings.HasPrefix(low, "ringo://"):
			u, err := url.Parse(a)
			if err != nil {
				return ""
			}
			if n := u.Query().Get("number"); n != "" {
				return cleanDialTarget(n)
			}
			if p := strings.TrimPrefix(u.Path, "/"); p != "" {
				return cleanDialTarget(p)
			}
			return cleanDialTarget(u.Host) // ringo://104 puts the number in the host
		case strings.HasPrefix(low, "--dial="):
			return cleanDialTarget(a[len("--dial="):])
		}
	}
	return ""
}

// cleanDialTarget drops URI parameters and percent-encoding, then normalizes:
// tel:+98;ext=4 and tel:%2B98 must both reach the engine as "+98".
func cleanDialTarget(s string) string {
	if i := strings.IndexAny(s, ";?"); i >= 0 {
		s = s[:i]
	}
	if u, err := url.PathUnescape(s); err == nil {
		s = u
	}
	return phone.Normalize(s)
}
