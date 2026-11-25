package gosip

import (
	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
)

// ensureClient (re)creates the SIP client and dialog caches when the local
// address used to reach the PBX changes (e.g. after a network switch).
func (e *Engine) ensureClient(ip, user string) (*sipgo.Client, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.client != nil && e.localIP == ip {
		return e.client, nil
	}
	if e.client != nil {
		_ = e.client.Close()
	}
	c, err := sipgo.NewClient(e.ua, sipgo.WithClientHostname(ip), sipgo.WithClientPort(e.port))
	if err != nil {
		return nil, err
	}
	contact := sip.ContactHeader{Address: sip.Uri{Scheme: "sip", User: user, Host: ip, Port: e.port}}
	e.client, e.localIP = c, ip
	e.dua = &sipgo.DialogUA{Client: c, ContactHDR: contact}
	e.dcc = sipgo.NewDialogClientCache(c, contact)
	e.dss = sipgo.NewDialogServerCache(c, contact)
	return c, nil
}
