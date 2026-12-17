// Package gosip implements engine.SipEngine in pure Go on top of emiago/sipgo.
package gosip

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"

	"github.com/example/softphone/internal/engine"
)

type account struct {
	cfg    engine.AccountConfig
	secret string
	cancel context.CancelFunc
}

// Engine is the sipgo-backed SipEngine.
type Engine struct {
	mu       sync.Mutex
	ua       *sipgo.UserAgent
	client   *sipgo.Client
	server   *sipgo.Server
	cancel   context.CancelFunc
	localIP  string
	port     int
	accounts map[engine.AccountID]*account
	dua      *sipgo.DialogUA
	dcc      *sipgo.DialogClientCache
	dss      *sipgo.DialogServerCache
	calls    map[string]*call
	audio    AudioIO
	devIn    string
	devOut   string
	muted    bool
	fwd      forwarding
	dnd      bool
	dndCode  int
	callWait bool
	autoAns  int
	rtpMin   int
	rtpMax   int
	sipPort  int
	stun     string
	dscp     int
	noise    bool
	agc      bool
	subs     map[int]chan engine.Event
	subSeq   int
	// RegExpiry is the REGISTER expiry in seconds (default 300).
	RegExpiry int
}

func New() *Engine {
	return &Engine{callWait: true, dndCode: 486, rtpMin: 10000, rtpMax: 20000, calls: map[string]*call{}, accounts: map[engine.AccountID]*account{}, subs: map[int]chan engine.Event{}, RegExpiry: 300}
}

// outboundIP finds the local address used to reach host (no packet is sent).
func outboundIP(host string, port int) (string, error) {
	c, err := net.Dial("udp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return "", err
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String(), nil
}

func (e *Engine) Start(ctx context.Context) error {
	ua, err := sipgo.NewUA(sipgo.WithUserAgent("Ringo"))
	if err != nil {
		return err
	}
	e.ua = ua
	e.server, err = sipgo.NewServer(ua)
	if err != nil {
		return err
	}
	e.registerCallHandlers()
	e.server.OnOptions(func(req *sip.Request, tx sip.ServerTransaction) {
		_ = tx.Respond(sip.NewResponseFromRequest(req, 200, "OK", nil))
	})
	// PBXs send NOTIFY (e.g. voicemail MWI); acknowledge so they stop retrying.
	e.server.OnNotify(func(req *sip.Request, tx sip.ServerTransaction) {
		_ = tx.Respond(sip.NewResponseFromRequest(req, 200, "OK", nil))
	})
	// Reserve a UDP port shared by server (inbound) and client (outbound).
	pc, err := net.ListenPacket("udp", net.JoinHostPort("0.0.0.0", strconv.Itoa(e.sipPort)))
	if err != nil {
		return err
	}
	e.port = pc.LocalAddr().(*net.UDPAddr).Port
	sctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
	go func() { _ = e.server.ServeUDP(pc) }()
	go func() { <-sctx.Done(); _ = pc.Close() }()
	return nil
}

func (e *Engine) Stop(ctx context.Context) error {
	// Hang up every call first so the PBX is not left with orphaned legs.
	e.mu.Lock()
	ids := make([]string, 0, len(e.calls))
	for id := range e.calls {
		ids = append(ids, id)
	}
	e.mu.Unlock()
	for _, id := range ids {
		hc, cancel := context.WithTimeout(ctx, 3*time.Second)
		_ = e.Hangup(hc, engine.CallID(id))
		cancel()
	}
	e.mu.Lock()
	accs := make([]engine.AccountID, 0, len(e.accounts))
	for id := range e.accounts {
		accs = append(accs, id)
	}
	e.mu.Unlock()
	for _, id := range accs {
		_ = e.Unregister(ctx, id)
	}
	if e.cancel != nil {
		e.cancel()
	}
	if e.client != nil {
		_ = e.client.Close()
	}
	if e.ua != nil {
		_ = e.ua.Close()
	}
	return nil
}

func (e *Engine) emit(ev engine.Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, ch := range e.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (e *Engine) Subscribe() (<-chan engine.Event, func()) {
	e.mu.Lock()
	defer e.mu.Unlock()
	id := e.subSeq
	e.subSeq++
	ch := make(chan engine.Event, 64)
	e.subs[id] = ch
	return ch, func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		if c, ok := e.subs[id]; ok {
			delete(e.subs, id)
			close(c)
		}
	}
}

// ErrRegistration carries the final status of a failed REGISTER.
type ErrRegistration struct {
	Code   int
	Reason string
}

func (r ErrRegistration) Error() string {
	return fmt.Sprintf("registration failed: %d %s", r.Code, r.Reason)
}

// register sends one REGISTER (with digest retry) and returns the final response.
func (e *Engine) register(ctx context.Context, a *account, expires int) error {
	port := a.cfg.Port
	if port == 0 {
		port = 5060
	}
	ip, err := outboundIP(a.cfg.Domain, port)
	if err != nil {
		return err
	}
	client, err := e.ensureClient(ip, a.cfg.Username)
	if err != nil {
		return err
	}

	var recipient sip.Uri
	if err := sip.ParseUri(fmt.Sprintf("sip:%s@%s:%d", a.cfg.Username, a.cfg.Domain, port), &recipient); err != nil {
		return err
	}
	req := sip.NewRequest(sip.REGISTER, recipient)
	req.AppendHeader(sip.NewHeader("Contact", fmt.Sprintf("<sip:%s@%s:%d>", a.cfg.Username, ip, e.port)))
	req.AppendHeader(sip.NewHeader("Expires", strconv.Itoa(expires)))
	if t := a.cfg.Transport; t != "" {
		req.SetTransport(upper(t))
	}
	res, err := client.Do(ctx, req, sipgo.ClientRequestRegisterBuild)
	if err != nil {
		return err
	}
	if res.StatusCode == 401 || res.StatusCode == 407 {
		res, err = client.DoDigestAuth(ctx, req, res, sipgo.DigestAuth{Username: a.cfg.Username, Password: a.secret})
		if err != nil {
			return err
		}
	}
	if res.StatusCode != 200 {
		return ErrRegistration{Code: int(res.StatusCode), Reason: res.Reason}
	}
	return nil
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

func (e *Engine) Register(ctx context.Context, cfg engine.AccountConfig, secret string) error {
	if e.ua == nil {
		return errors.New("engine not started")
	}
	a := &account{cfg: cfg, secret: secret}
	e.mu.Lock()
	if old := e.accounts[cfg.ID]; old != nil && old.cancel != nil {
		old.cancel()
	}
	rctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	e.accounts[cfg.ID] = a
	e.mu.Unlock()

	if err := e.register(ctx, a, e.regExpiry()); err != nil {
		slog.Warn("sip: registration failed", "account", cfg.ID, "domain", cfg.Domain, "err", err)
		cancel()
		ev := engine.Event{Kind: engine.EvRegistrationFailed, Account: cfg.ID, Reason: err.Error()}
		var re ErrRegistration
		if errors.As(err, &re) {
			ev.Code = re.Code
		}
		e.emit(ev)
		return err
	}
	slog.Info("sip: registered", "account", cfg.ID, "domain", cfg.Domain)
	e.emit(engine.Event{Kind: engine.EvRegistrationOK, Account: cfg.ID})
	go e.refresh(rctx, a)
	return nil
}

// refresh re-registers at half the expiry; failures are reported and retried.
func (e *Engine) refresh(ctx context.Context, a *account) {
	every := time.Duration(e.regExpiry()) * time.Second / 2
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
		rc, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := e.register(rc, a, e.regExpiry())
		cancel()
		if err != nil {
			slog.Warn("sip: re-registration failed", "account", a.cfg.ID, "err", err)
			e.emit(engine.Event{Kind: engine.EvRegistrationFailed, Account: a.cfg.ID, Reason: err.Error()})
			every = 15 * time.Second
			continue
		}
		e.emit(engine.Event{Kind: engine.EvRegistrationOK, Account: a.cfg.ID})
		every = time.Duration(e.regExpiry()) * time.Second / 2
	}
}

func (e *Engine) Unregister(ctx context.Context, id engine.AccountID) error {
	e.mu.Lock()
	a := e.accounts[id]
	delete(e.accounts, id)
	e.mu.Unlock()
	if a == nil {
		return nil
	}
	if a.cancel != nil {
		a.cancel()
	}
	err := e.register(ctx, a, 0)
	e.emit(engine.Event{Kind: engine.EvUnregistered, Account: id})
	return err
}

var _ engine.SipEngine = (*Engine)(nil)
