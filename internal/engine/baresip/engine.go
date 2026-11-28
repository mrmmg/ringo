package baresip

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/example/softphone/internal/engine"
)

// Command names below follow baresip's ctrl_tcp/menu modules. They MUST be
// verified against the exact bundled version (T-030, docs/engine-spike.md).
const (
	cmdUANew    = "uanew"
	cmdDial     = "dial"
	cmdAccept   = "accept"
	cmdHangup   = "hangup"
	cmdHold     = "hold"
	cmdResume   = "resume"
	cmdMute     = "mute"
	cmdDTMF     = "sndcode"
	cmdTransfer = "transfer"
)

// AccountString builds baresip's account line. The secret is passed only
// here, at runtime, and is never written to disk by us.
func AccountString(a engine.AccountConfig, secret string) string {
	transport := strings.ToLower(a.Transport)
	if transport == "" {
		transport = "udp"
	}
	host := a.Domain
	if a.Port != 0 {
		host += ":" + strconv.Itoa(a.Port)
	}
	return fmt.Sprintf("<sip:%s@%s;transport=%s>;auth_pass=%s;regint=300",
		url.PathEscape(a.Username), host, transport, url.QueryEscape(secret))
}

// Engine implements engine.SipEngine over a Client.
type Engine struct {
	mu      sync.Mutex
	cli     *Client
	dial    func(ctx context.Context) (*Client, error)
	stop    func()
	subs    map[int]chan engine.Event
	subSeq  int
	accAddr map[string]engine.AccountID // baresip account address -> our id
}

// New creates an engine. dial connects to a running sidecar's ctrl_tcp.
func New(dial func(ctx context.Context) (*Client, error), stop func()) *Engine {
	return &Engine{dial: dial, stop: stop, subs: map[int]chan engine.Event{}, accAddr: map[string]engine.AccountID{}}
}

// DialLocal returns a dial func for a loopback ctrl_tcp port (T-035: 127.0.0.1 only).
func DialLocal(port int) func(context.Context) (*Client, error) {
	return func(ctx context.Context) (*Client, error) {
		var d net.Dialer
		conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
		if err != nil {
			return nil, err
		}
		return NewClient(conn), nil
	}
}

func (e *Engine) Start(ctx context.Context) error {
	cli, err := e.dial(ctx)
	if err != nil {
		return err
	}
	e.mu.Lock()
	e.cli = cli
	e.mu.Unlock()
	go e.pump(cli)
	return nil
}

func (e *Engine) pump(cli *Client) {
	for ev := range cli.Events() {
		e.mu.Lock()
		acc := e.accAddr[ev.AccountAddr]
		e.mu.Unlock()
		if out, ok := MapEvent(ev, acc); ok {
			e.emit(out)
		}
	}
	e.emit(engine.Event{Kind: engine.EvEngineExited})
}

// MapEvent converts a baresip event to an engine event.
func MapEvent(ev Event, acc engine.AccountID) (engine.Event, bool) {
	base := engine.Event{Account: acc, Call: engine.CallID(ev.ID), Remote: ev.PeerURI, Reason: ev.Param}
	switch ev.Type {
	case "REGISTER_OK":
		base.Kind = engine.EvRegistrationOK
	case "REGISTER_FAIL":
		base.Kind = engine.EvRegistrationFailed
	case "UNREGISTERING":
		base.Kind = engine.EvUnregistered
	case "CALL_INCOMING":
		base.Kind = engine.EvCallIncoming
	case "CALL_RINGING":
		base.Kind = engine.EvCallRinging
	case "CALL_ESTABLISHED":
		base.Kind = engine.EvCallEstablished
	case "CALL_CLOSED":
		base.Kind = engine.EvCallClosed
		// baresip puts "<code> <reason>" in param when available.
		if f := strings.Fields(ev.Param); len(f) > 0 {
			if n, err := strconv.Atoi(f[0]); err == nil {
				base.Code = n
			}
		}
	case "CALL_HOLD":
		base.Kind = engine.EvCallHeld
	case "CALL_RESUME":
		base.Kind = engine.EvCallResumed
	case "CALL_DTMF_START":
		base.Kind = engine.EvDTMF
		if r := []rune(ev.Param); len(r) > 0 {
			base.Digit = r[0]
		}
	default:
		return engine.Event{}, false
	}
	return base, true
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

var errNotStarted = errors.New("baresip: engine not started")

func (e *Engine) do(ctx context.Context, cmd, params string) error {
	e.mu.Lock()
	cli := e.cli
	e.mu.Unlock()
	if cli == nil {
		return errNotStarted
	}
	_, err := cli.Do(ctx, cmd, params)
	return err
}

func (e *Engine) Stop(context.Context) error {
	e.mu.Lock()
	cli := e.cli
	e.cli = nil
	e.mu.Unlock()
	if cli != nil {
		_ = cli.Close()
	}
	if e.stop != nil {
		e.stop()
	}
	return nil
}

func (e *Engine) Register(ctx context.Context, acc engine.AccountConfig, secret string) error {
	e.mu.Lock()
	e.accAddr[fmt.Sprintf("sip:%s@%s", acc.Username, acc.Domain)] = acc.ID
	e.mu.Unlock()
	return e.do(ctx, cmdUANew, AccountString(acc, secret))
}

func (e *Engine) Unregister(ctx context.Context, id engine.AccountID) error {
	return e.do(ctx, "unregister", string(id))
}

func (e *Engine) Dial(ctx context.Context, id engine.AccountID, target string) (engine.CallID, error) {
	if strings.TrimSpace(target) == "" {
		return "", errors.New("empty target")
	}
	return "", e.do(ctx, cmdDial, target)
}

func (e *Engine) Answer(ctx context.Context, id engine.CallID) error { return e.do(ctx, cmdAccept, "") }
func (e *Engine) Reject(ctx context.Context, id engine.CallID, code int) error {
	return e.do(ctx, cmdHangup, strconv.Itoa(code))
}
func (e *Engine) Hangup(ctx context.Context, id engine.CallID) error { return e.do(ctx, cmdHangup, "") }
func (e *Engine) Hold(ctx context.Context, id engine.CallID, on bool) error {
	if on {
		return e.do(ctx, cmdHold, "")
	}
	return e.do(ctx, cmdResume, "")
}
func (e *Engine) Mute(ctx context.Context, on bool) error { return e.do(ctx, cmdMute, "") }
func (e *Engine) SendDTMF(ctx context.Context, id engine.CallID, d rune) error {
	return e.do(ctx, cmdDTMF, string(d))
}
func (e *Engine) TransferBlind(ctx context.Context, id engine.CallID, target string) error {
	return e.do(ctx, cmdTransfer, target)
}
func (e *Engine) SetAudioDevices(ctx context.Context, in, out *string) error {
	// shortcut: device switching needs per-OS verification in T-030.
	return errors.New("baresip: SetAudioDevices not implemented")
}

// SetNAT would need netstring commands for `stun_server` and the RTP TOS value.
// ponytail: left out because the gosip engine is the shipping one; add the
// netstring commands when baresip is actually selectable from settings.
func (e *Engine) SetNAT(string, int) {}

// SetAudioProcessing maps to baresip's `audio.webrtc` module when that engine is
// used; until then the flags are ignored here.
func (e *Engine) SetAudioProcessing(bool, bool) {}

var _ engine.SipEngine = (*Engine)(nil)
