package gosip

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"

	"github.com/example/softphone/internal/engine"
	"github.com/example/softphone/internal/media"
)

// AudioIO is the microphone/speaker side (media.Audio implements it).
type AudioIO interface {
	Open(inputID, outputID string) error
	Release()
	Source() media.PCMSource
	Sink() media.PCMSink
}

// SetAudio injects the audio devices (nil = silent calls, used by tests).
func (e *Engine) SetAudio(a AudioIO) { e.mu.Lock(); e.audio = a; e.mu.Unlock() }

var supported = []uint8{media.PTPCMU, media.PTPCMA}

type dialog interface {
	Do(ctx context.Context, req *sip.Request) (*sip.Response, error)
	WriteRequest(req *sip.Request) error
	Bye(ctx context.Context) error
}

type call struct {
	id         string
	acc        engine.AccountID
	cfg        engine.AccountConfig
	incoming   bool
	remote     string
	remoteName string

	dc *sipgo.DialogClientSession
	ds *sipgo.DialogServerSession

	rtp      *media.Session
	offer    media.Offer // remote offer/answer
	local    media.Offer
	target   sip.Uri // remote target for in-dialog requests
	cancel   context.CancelFunc
	answered bool
	held     bool
	endOnce  sync.Once
	silent   bool // forwarded before ringing: manager already told
	fwdSent  atomic.Bool
	mediaOn  atomic.Bool // audio devices are in use for this call
	amu      sync.Mutex  // serializes Answer (user vs auto-answer)
	ringSent atomic.Bool
}

func (c *call) dlg() dialog {
	if c.dc != nil {
		return c.dc
	}
	return c.ds
}

func (e *Engine) callByID(id engine.CallID) (*call, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	c := e.calls[string(id)]
	if c == nil {
		return nil, errors.New("gosip: no such call")
	}
	return c, nil
}

// end tears a call down exactly once and tells the manager.
func (e *Engine) end(c *call, code int, reason string) {
	c.endOnce.Do(func() {
		if c.cancel != nil {
			c.cancel()
		}
		if c.rtp != nil {
			c.rtp.Close()
		}
		e.mu.Lock()
		delete(e.calls, c.id)
		idle := len(e.calls) == 0
		au := e.audio
		e.mu.Unlock()
		if idle && au != nil {
			au.Release() // do not keep the microphone open between calls
		}
		slog.Info("sip: call closed", "call", c.id, "code", code, "reason", reason)
		if !c.silent {
			e.emit(engine.Event{Kind: engine.EvCallClosed, Account: c.acc, Call: engine.CallID(c.id), Remote: c.remote, Code: code, Reason: reason})
		}
	})
}

func (e *Engine) accountFor(id engine.AccountID) (*account, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	a := e.accounts[id]
	if a == nil {
		return nil, errors.New("gosip: account not registered")
	}
	return a, nil
}

func (e *Engine) localOffer(ip string, port int, dir media.Direction) media.Offer {
	return media.Offer{IP: ip, Port: port, Payloads: supported, DTMFPT: 101, Direction: dir}
}

// startMedia wires RTP to the audio devices once both SDPs are known.
func (e *Engine) startMedia(c *call) error {
	pt, ok := media.Negotiate(c.offer, supported)
	if !ok {
		slog.Warn("sip: no common codec", "call", c.id)
		return errors.New("no common codec")
	}
	codec, _ := media.ByPT(pt)
	e.mu.Lock()
	au, in, out, muted, noise, agc := e.audio, e.devIn, e.devOut, e.muted, e.noise, e.agc
	e.mu.Unlock()
	if noise || agc {
		c.rtp.SetProcessor(media.NewProcessor(media.ProcessorConfig{Noise: noise, AGC: agc}))
	}
	var src media.PCMSource
	var sink media.PCMSink
	if au != nil {
		if err := au.Open(in, out); err != nil {
			slog.Error("sip: cannot open audio devices", "call", c.id, "err", err)
			return err
		}
		src, sink = au.Source(), au.Sink()
	}
	c.mediaOn.Store(au != nil)
	c.rtp.SetMuted(muted)
	c.rtp.OnDTMF = func(d rune) {
		e.emit(engine.Event{Kind: engine.EvDTMF, Account: c.acc, Call: engine.CallID(c.id), Digit: d})
	}
	slog.Info("sip: media started", "call", c.id, "codec", codec.Name, "remote", fmt.Sprintf("%s:%d", c.offer.IP, c.offer.Port), "audio", au != nil, "muted", muted)
	c.rtp.Start(&net.UDPAddr{IP: net.ParseIP(c.offer.IP), Port: c.offer.Port}, codec, c.offer.DTMFPT, src, sink)
	return nil
}

// callerName is the name the provider attached to the caller, if any. Trunks put
// the trusted CNAM in P-Asserted-Identity; a plain PBX often fills in From.
func callerName(req *sip.Request) string {
	if h := req.GetHeader("P-Asserted-Identity"); h != nil {
		if n := nameOf(h.Value()); n != "" {
			return n
		}
	}
	if f := req.From(); f != nil {
		return strings.TrimSpace(f.DisplayName)
	}
	return ""
}

// nameOf pulls the display name out of an address header value: `"Ali" <sip:…>`.
// A bare URI has no name, so refuse anything that still looks like an address.
func nameOf(v string) string {
	if i := strings.IndexByte(v, '<'); i >= 0 {
		v = v[:i]
	}
	v = strings.Trim(strings.TrimSpace(v), `"`)
	if v == "" || strings.Contains(v, "@") || strings.HasPrefix(strings.ToLower(v), "sip:") {
		return ""
	}
	return v
}

func sipURI(user, host string, port int) (sip.Uri, error) {
	var u sip.Uri
	s := fmt.Sprintf("sip:%s@%s", user, host)
	if port != 0 && port != 5060 {
		s += fmt.Sprintf(":%d", port)
	}
	return u, sip.ParseUri(s, &u)
}

func (e *Engine) Dial(ctx context.Context, id engine.AccountID, target string) (engine.CallID, error) {
	a, err := e.accountFor(id)
	if err != nil {
		return "", err
	}
	if target == "" {
		return "", errors.New("empty target")
	}
	port := a.cfg.Port
	if port == 0 {
		port = 5060
	}
	rs, err := media.Listen(e.rtpRange())
	if err != nil {
		return "", err
	}
	ip, err := outboundIP(a.cfg.Domain, port)
	if err != nil {
		rs.Close()
		return "", err
	}
	if _, err := e.ensureClient(ip, a.cfg.Username); err != nil {
		rs.Close()
		return "", err
	}
	recipient, err := sipURI(target, a.cfg.Domain, a.cfg.Port)
	if err != nil {
		rs.Close()
		return "", err
	}
	e.mark(rs)
	pip, pport := e.publicAddr(rs, ip)
	local := e.localOffer(pip, pport, media.SendRecv)
	req := sip.NewRequest(sip.INVITE, recipient)
	req.AppendHeader(sip.NewHeader("Content-Type", "application/sdp"))
	req.SetBody(media.BuildSDP(local, time.Now().UnixNano()/1e6))
	from := sip.FromHeader{DisplayName: a.cfg.Username, Address: sip.Uri{Scheme: "sip", User: a.cfg.Username, Host: a.cfg.Domain}}
	from.Params.Add("tag", sip.GenerateTagN(16))
	req.AppendHeader(&from)
	req.SetTransport(upperOr(a.cfg.Transport, "UDP"))

	e.mu.Lock()
	dcc := e.dcc
	e.mu.Unlock()
	dc, err := dcc.WriteInvite(ctx, req)
	if err != nil {
		rs.Close()
		return "", err
	}
	cctx, cancel := context.WithCancel(context.Background())
	c := &call{id: req.CallID().Value(), acc: id, cfg: a.cfg, remote: target, dc: dc, rtp: rs, local: local, cancel: cancel}
	e.mu.Lock()
	e.calls[c.id] = c
	e.mu.Unlock()
	go e.runOutgoing(cctx, c, a)
	return engine.CallID(c.id), nil
}

func upperOr(s, def string) string {
	if s == "" {
		return def
	}
	return upper(s)
}

func (e *Engine) runOutgoing(ctx context.Context, c *call, a *account) {
	err := c.dc.WaitAnswer(ctx, sipgo.AnswerOptions{
		Username: a.cfg.Username, Password: a.secret,
		OnResponse: func(res *sip.Response) error {
			// The PBX may send both 180 and 183; tell the manager only once.
			if (res.StatusCode == 180 || res.StatusCode == 183) && c.ringSent.CompareAndSwap(false, true) {
				e.emit(engine.Event{Kind: engine.EvCallRinging, Account: c.acc, Call: engine.CallID(c.id)})
			}
			return nil
		},
	})
	if err != nil {
		code, reason := 0, err.Error()
		var dr sipgo.ErrDialogResponse
		var drp *sipgo.ErrDialogResponse
		switch {
		// sipgo returns the error both by value and by pointer; match each.
		case errors.As(err, &drp) && drp.Res != nil:
			code, reason = int(drp.Res.StatusCode), drp.Res.Reason
		case errors.As(err, &dr) && dr.Res != nil:
			code, reason = int(dr.Res.StatusCode), dr.Res.Reason
		case errors.Is(err, context.Canceled):
			code, reason = 487, "Request Terminated"
		}
		e.end(c, code, reason)
		return
	}
	res := c.dc.InviteResponse
	offer, err := media.ParseSDP(res.Body())
	if err == nil {
		c.offer = offer
		if ct := res.Contact(); ct != nil {
			c.target = ct.Address
		}
		err = e.startMedia(c)
	}
	if err != nil {
		_ = c.dc.Ack(ctx)
		_ = c.dc.Bye(context.Background())
		e.end(c, 488, err.Error())
		return
	}
	if err := c.dc.Ack(ctx); err != nil {
		e.end(c, 0, err.Error())
		return
	}
	c.answered = true
	e.emit(engine.Event{Kind: engine.EvCallEstablished, Account: c.acc, Call: engine.CallID(c.id)})
	<-c.dc.Context().Done() // remote BYE or local teardown
	e.end(c, 200, "BYE")
}

// registerCallHandlers installs inbound INVITE/ACK/BYE/CANCEL handling.
func (e *Engine) registerCallHandlers() {
	e.server.OnInvite(e.onInvite)
	e.server.OnAck(func(req *sip.Request, tx sip.ServerTransaction) {
		e.mu.Lock()
		dss := e.dss
		e.mu.Unlock()
		if dss != nil {
			_ = dss.ReadAck(req, tx)
		}
	})
	e.server.OnBye(func(req *sip.Request, tx sip.ServerTransaction) {
		e.mu.Lock()
		dss, dcc := e.dss, e.dcc
		e.mu.Unlock()
		if dss != nil && dss.ReadBye(req, tx) == nil {
			return
		}
		if dcc != nil && dcc.ReadBye(req, tx) == nil {
			return
		}
		_ = tx.Respond(sip.NewResponseFromRequest(req, 481, "Call/Transaction Does Not Exist", nil))
	})
	e.server.OnCancel(func(req *sip.Request, tx sip.ServerTransaction) {
		_ = tx.Respond(sip.NewResponseFromRequest(req, 200, "OK", nil))
	})
}

func (e *Engine) onInvite(req *sip.Request, tx sip.ServerTransaction) {
	if to := req.To(); to != nil {
		if tag, _ := to.Params.Get("tag"); tag != "" {
			e.onReinvite(req, tx)
			return
		}
	}
	e.mu.Lock()
	act, code := decideIncoming(e.dnd, e.dndCode, e.callWait, len(e.calls))
	e.mu.Unlock()
	if act == actReject {
		_ = tx.Respond(sip.NewResponseFromRequest(req, code, reasonFor(code), nil))
		from := ""
		if f := req.From(); f != nil {
			from = f.Address.User
		}
		e.emit(engine.Event{Kind: engine.EvCallRejected, Call: engine.CallID(req.CallID().Value()), Remote: from, RemoteName: callerName(req), Code: code})
		return
	}
	e.mu.Lock()
	dss := e.dss
	var acc *account
	for _, a := range e.accounts {
		if a.cfg.Username == req.Recipient.User {
			acc = a
		}
		if acc == nil {
			acc = a // single-account fallback
		}
	}
	e.mu.Unlock()
	if dss == nil || acc == nil {
		_ = tx.Respond(sip.NewResponseFromRequest(req, 480, "Temporarily Unavailable", nil))
		return
	}
	offer, err := media.ParseSDP(req.Body())
	if err != nil {
		_ = tx.Respond(sip.NewResponseFromRequest(req, 488, "Not Acceptable Here", nil))
		return
	}
	if _, ok := media.Negotiate(offer, supported); !ok {
		_ = tx.Respond(sip.NewResponseFromRequest(req, 488, "Not Acceptable Here", nil))
		return
	}
	ds, err := dss.ReadInvite(req, tx)
	if err != nil {
		_ = tx.Respond(sip.NewResponseFromRequest(req, 400, "Bad Request", nil))
		return
	}
	rs, err := media.Listen(e.rtpRange())
	if err != nil {
		_ = ds.Respond(500, "Server Error", nil)
		return
	}
	remote := ""
	if f := req.From(); f != nil {
		remote = f.Address.User
	}
	c := &call{id: req.CallID().Value(), acc: acc.cfg.ID, cfg: acc.cfg, incoming: true, remote: remote, remoteName: callerName(req), ds: ds, rtp: rs, offer: offer}
	if ct := req.Contact(); ct != nil {
		c.target = ct.Address
	}
	e.mark(rs)
	e.mu.Lock()
	lip := e.localIP
	e.mu.Unlock()
	c.local = e.localOffer(lip, rs.LocalPort(), media.SendRecv)
	e.mu.Lock()
	e.calls[c.id] = c
	e.mu.Unlock()
	mode, target, secs := e.fwdConfig()
	e.mu.Lock()
	busy := len(e.calls) > 1 // another call exists besides this one
	e.mu.Unlock()
	if target != "" && (mode == fwdAlways || (mode == fwdBusy && busy)) {
		c.silent = true
		e.forward(c, target)
		e.emit(engine.Event{Kind: engine.EvCallForwarded, Account: c.acc, Call: engine.CallID(c.id), Remote: remote})
		return
	}
	_ = ds.Respond(180, "Ringing", nil)
	e.emit(engine.Event{Kind: engine.EvCallIncoming, Account: c.acc, Call: engine.CallID(c.id), Remote: remote, RemoteName: c.remoteName})
	if target != "" && mode == fwdNoAnswer {
		go func() {
			select {
			case <-time.After(time.Duration(secs) * time.Second):
				if !c.answered {
					e.forward(c, target)
				}
			case <-ds.Context().Done():
			}
		}()
	}
	if secs := e.autoAnswerSecs(); secs > 0 && !busy {
		go func() {
			select {
			case <-time.After(time.Duration(secs) * time.Second):
				_ = e.Answer(context.Background(), engine.CallID(c.id)) // no-op if the user answered first
			case <-ds.Context().Done():
			}
		}()
	}
	// IMPORTANT: this handler must not return while the call is alive. sipgo
	// terminates the INVITE transaction as soon as the handler returns, and with
	// no final response sent yet that kills the dialog (the call would be
	// reported as missed the instant it arrives). Block until the dialog ends.
	<-ds.Context().Done()
	endCode := 487
	if c.fwdSent.Load() {
		endCode = 302
	} else if c.answered {
		endCode = 200
	}
	e.end(c, endCode, "ended")
}

// onReinvite handles a remote hold/resume (media direction change).
func (e *Engine) onReinvite(req *sip.Request, tx sip.ServerTransaction) {
	e.mu.Lock()
	c := e.calls[req.CallID().Value()]
	e.mu.Unlock()
	offer, err := media.ParseSDP(req.Body())
	if c == nil || err != nil {
		_ = tx.Respond(sip.NewResponseFromRequest(req, 481, "Call/Transaction Does Not Exist", nil))
		return
	}
	c.offer = offer
	remoteHold := offer.Direction == media.SendOnly || offer.Direction == media.Inactive
	dir := media.SendRecv
	if remoteHold {
		dir = media.RecvOnly
		if offer.Direction == media.Inactive {
			dir = media.Inactive
		}
	}
	c.rtp.SetHeld(remoteHold)
	l := c.local
	l.Direction = dir
	res := sip.NewSDPResponseFromRequest(req, media.BuildSDP(l, time.Now().UnixNano()/1e6))
	e.mu.Lock()
	ip := e.localIP
	port := e.port
	e.mu.Unlock()
	res.AppendHeader(&sip.ContactHeader{Address: sip.Uri{Scheme: "sip", User: c.cfg.Username, Host: ip, Port: port}})
	_ = tx.Respond(res)
	kind := engine.EvCallResumed
	if remoteHold {
		kind = engine.EvCallHeld
	}
	e.emit(engine.Event{Kind: kind, Account: c.acc, Call: engine.CallID(c.id)})
}

func (e *Engine) Answer(ctx context.Context, id engine.CallID) error {
	c, err := e.callByID(id)
	if err != nil {
		return err
	}
	c.amu.Lock()
	defer c.amu.Unlock()
	if !c.incoming || c.ds == nil || c.answered {
		return errors.New("gosip: not an unanswered incoming call")
	}
	if err := e.startMedia(c); err != nil {
		_ = c.ds.Respond(488, "Not Acceptable Here", nil)
		return err
	}
	// Resolve the address we advertise before the SDP leaves the app: behind NAT
	// the local one is unroutable. No-op when no STUN server is configured.
	e.mu.Lock()
	lip := e.localIP
	e.mu.Unlock()
	c.local.IP, c.local.Port = e.publicAddr(c.rtp, lip)
	if err := c.ds.RespondSDP(media.BuildSDP(c.local, time.Now().UnixNano()/1e6)); err != nil {
		return err
	}
	c.answered = true
	e.emit(engine.Event{Kind: engine.EvCallEstablished, Account: c.acc, Call: id})
	return nil
}

func reasonFor(code int) string {
	switch code {
	case 486:
		return "Busy Here"
	case 603:
		return "Decline"
	}
	return "Rejected"
}

func (e *Engine) Reject(ctx context.Context, id engine.CallID, code int) error {
	c, err := e.callByID(id)
	if err != nil {
		return err
	}
	if !c.incoming || c.answered {
		return errors.New("gosip: not a ringing incoming call")
	}
	if code < 400 || code > 699 {
		code = 603
	}
	err = c.ds.Respond(code, reasonFor(code), nil)
	e.end(c, code, reasonFor(code))
	return err
}

func (e *Engine) Hangup(ctx context.Context, id engine.CallID) error {
	c, err := e.callByID(id)
	if err != nil {
		return err
	}
	switch {
	case c.answered:
		err = c.dlg().Bye(ctx)
		e.end(c, 200, "BYE")
	case c.incoming:
		err = c.ds.Respond(603, "Decline", nil)
		e.end(c, 603, "Decline")
	default: // outgoing, not answered: cancelling the context sends CANCEL
		c.cancel()
	}
	return err
}

// reinvite sends a media-direction change inside the dialog and ACKs the 2xx.
func (e *Engine) reinvite(ctx context.Context, c *call, dir media.Direction) error {
	if c.target.Host == "" {
		return errors.New("gosip: no remote target")
	}
	l := c.local
	l.Direction = dir
	req := sip.NewRequest(sip.INVITE, c.target)
	req.AppendHeader(sip.NewHeader("Content-Type", "application/sdp"))
	req.SetBody(media.BuildSDP(l, time.Now().UnixNano()/1e6))
	res, err := c.dlg().Do(ctx, req)
	if err != nil {
		return err
	}
	if res.StatusCode != 200 {
		return fmt.Errorf("re-INVITE rejected: %d %s", res.StatusCode, res.Reason)
	}
	return c.dlg().WriteRequest(sip.NewRequest(sip.ACK, c.target))
}

func (e *Engine) Hold(ctx context.Context, id engine.CallID, on bool) error {
	c, err := e.callByID(id)
	if err != nil {
		return err
	}
	if !c.answered {
		return errors.New("gosip: call not established")
	}
	dir := media.SendRecv
	if on {
		dir = media.SendOnly
	}
	c.rtp.SetHeld(on) // stop audio first so nothing leaks while signalling
	if err := e.reinvite(ctx, c, dir); err != nil {
		c.rtp.SetHeld(!on)
		return err
	}
	c.held = on
	kind := engine.EvCallResumed
	if on {
		kind = engine.EvCallHeld
	}
	e.emit(engine.Event{Kind: kind, Account: c.acc, Call: id})
	return nil
}

func (e *Engine) Mute(ctx context.Context, on bool) error {
	e.mu.Lock()
	e.muted = on
	cs := make([]*call, 0, len(e.calls))
	for _, c := range e.calls {
		cs = append(cs, c)
	}
	e.mu.Unlock()
	for _, c := range cs {
		c.rtp.SetMuted(on)
	}
	return nil
}

func (e *Engine) SendDTMF(ctx context.Context, id engine.CallID, d rune) error {
	c, err := e.callByID(id)
	if err != nil {
		return err
	}
	return c.rtp.SendDTMF(d)
}

// TransferBlind sends REFER (RFC 3515) and, once accepted, drops our leg.
func (e *Engine) TransferBlind(ctx context.Context, id engine.CallID, target string) error {
	c, err := e.callByID(id)
	if err != nil {
		return err
	}
	if !c.answered || c.target.Host == "" {
		return errors.New("gosip: call not established")
	}
	req := sip.NewRequest(sip.REFER, c.target)
	req.AppendHeader(sip.NewHeader("Refer-To", fmt.Sprintf("<sip:%s@%s>", target, c.cfg.Domain)))
	res, err := c.dlg().Do(ctx, req)
	if err != nil {
		return err
	}
	if res.StatusCode != 202 && res.StatusCode != 200 {
		return fmt.Errorf("transfer rejected: %d %s", res.StatusCode, res.Reason)
	}
	_ = c.dlg().Bye(ctx)
	e.end(c, 302, "Transferred")
	return nil
}

// SetAudioDevices remembers the devices. They apply to the next call, and also to a call
// in progress: reopening is transparent to RTP, which reads from the shared sample rings.
func (e *Engine) SetAudioDevices(ctx context.Context, in, out *string) error {
	e.mu.Lock()
	oldIn, oldOut := e.devIn, e.devOut
	if in != nil {
		e.devIn = *in
	}
	if out != nil {
		e.devOut = *out
	}
	changed := e.devIn != oldIn || e.devOut != oldOut
	au, newIn, newOut := e.audio, e.devIn, e.devOut
	live := false
	for _, c := range e.calls {
		if c.mediaOn.Load() {
			live = true
			break
		}
	}
	e.mu.Unlock()
	if changed && live && au != nil {
		if err := au.Open(newIn, newOut); err != nil {
			// Open closes the working devices first: put the previous ones back so the call keeps its audio.
			e.mu.Lock()
			e.devIn, e.devOut = oldIn, oldOut
			e.mu.Unlock()
			_ = au.Open(oldIn, oldOut)
			return err
		}
	}
	return nil
}
