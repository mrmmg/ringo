//go:build integration

// Package sipprobe holds manual integration checks against a real PBX.
// Run: SIP_SERVER=pbx.example.com SIP_USER=1001 SIP_PASS=... go test -tags integration -run TestRegister -v
package sipprobe

import (
	"crypto/md5"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func md5hex(s string) string { return fmt.Sprintf("%x", md5.Sum([]byte(s))) }

func build(server, user, callID, branch, tag string, cseq int, auth string) string {
	m := fmt.Sprintf("REGISTER sip:%[1]s SIP/2.0\r\nVia: SIP/2.0/UDP 0.0.0.0:5098;rport;branch=z9hG4bK%[4]s\r\nMax-Forwards: 70\r\n"+
		"From: <sip:%[2]s@%[1]s>;tag=%[5]s\r\nTo: <sip:%[2]s@%[1]s>\r\nCall-ID: %[3]s\r\nCSeq: %[6]d REGISTER\r\n"+
		"Contact: <sip:%[2]s@0.0.0.0:5098>\r\nExpires: 60\r\nUser-Agent: softphone-probe\r\n", server, user, callID, branch, tag, cseq)
	if auth != "" {
		m += "Authorization: " + auth + "\r\n"
	}
	return m + "Content-Length: 0\r\n\r\n"
}

func TestRegister(t *testing.T) {
	server, user, pass := os.Getenv("SIP_SERVER"), os.Getenv("SIP_USER"), os.Getenv("SIP_PASS")
	if server == "" || user == "" || pass == "" {
		t.Skip("SIP_SERVER/SIP_USER/SIP_PASS not set")
	}
	conn, err := net.Dial("udp", net.JoinHostPort(server, "5060"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	send := func(s string) string {
		_ = conn.SetDeadline(time.Now().Add(4 * time.Second))
		if _, err := conn.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				t.Fatalf("no reply: %v", err)
			}
			// skip requests the PBX sends us (e.g. OPTIONS qualify); want a response
			if strings.HasPrefix(string(buf[:n]), "SIP/2.0") {
				return string(buf[:n])
			}
		}
	}
	cid := fmt.Sprintf("probe-%d@softphone", time.Now().UnixNano())
	r1 := send(build(server, user, cid, "a1", "t1", 1, ""))
	t.Log("first reply:", strings.SplitN(r1, "\r\n", 2)[0])
	if !strings.HasPrefix(r1, "SIP/2.0 401") {
		t.Fatalf("expected 401 challenge, got %q", strings.SplitN(r1, "\r\n", 2)[0])
	}
	get := func(k string) string {
		m := regexp.MustCompile(k + `="([^"]*)"`).FindStringSubmatch(r1)
		if m == nil {
			return ""
		}
		return m[1]
	}
	realm, nonce := get("realm"), get("nonce")
	uri := "sip:" + server
	ha1 := md5hex(user + ":" + realm + ":" + pass)
	ha2 := md5hex("REGISTER:" + uri)
	resp := md5hex(ha1 + ":" + nonce + ":" + ha2)
	auth := fmt.Sprintf(`Digest username="%s", realm="%s", nonce="%s", uri="%s", response="%s", algorithm=MD5`, user, realm, nonce, uri, resp)
	r2 := send(build(server, user, cid, "a2", "t1", 2, auth))
	status := strings.SplitN(r2, "\r\n", 2)[0]
	t.Log("second reply:", status, "| realm:", realm)
	if !strings.HasPrefix(r2, "SIP/2.0 200") {
		t.Fatalf("registration failed: %s", status)
	}
	// unregister so the probe leaves no binding behind
	uri2 := "sip:" + server
	ha2 = md5hex("REGISTER:" + uri2)
	resp = md5hex(ha1 + ":" + nonce + ":" + ha2)
	auth = fmt.Sprintf(`Digest username="%s", realm="%s", nonce="%s", uri="%s", response="%s", algorithm=MD5`, user, realm, nonce, uri2, resp)
	un := strings.Replace(build(server, user, cid, "a3", "t1", 3, auth), "Expires: 60", "Expires: 0", 1)
	t.Log("unregister:", strings.SplitN(send(un), "\r\n", 2)[0])
}
