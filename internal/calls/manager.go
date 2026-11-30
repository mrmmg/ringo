// Package calls implements the call state machine on top of a SipEngine.
package calls

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/example/softphone/internal/engine"
	"github.com/example/softphone/internal/phone"
)

type State string

const (
	Dialing    State = "dialing"
	RingingOut State = "ringing_out"
	RingingIn  State = "ringing_in"
	Active     State = "active"
	Held       State = "held"
	Ended      State = "ended"
)

type Result string

const (
	ResultAnswered  Result = "answered"
	ResultMissed    Result = "missed"
	ResultRejected  Result = "rejected"
	ResultFailed    Result = "failed"
	ResultForwarded Result = "forwarded"
)

var ErrNoCall = errors.New("no such call")

type Call struct {
	ID        engine.CallID    `json:"id"`
	Account   engine.AccountID `json:"account"`
	Direction string           `json:"direction"`
	Remote    string           `json:"remote"`
	// RemoteName is the caller name supplied by the provider/PBX (empty if none).
	RemoteName string     `json:"remoteName,omitempty"`
	State      State      `json:"state"`
	Muted      bool       `json:"muted"`
	StartedAt  time.Time  `json:"startedAt"`
	AnsweredAt *time.Time `json:"answeredAt,omitempty"`
	Result     Result     `json:"result,omitempty"`
	EndCode    int        `json:"endCode,omitempty"`
	// EndReason is the reason phrase the server sent with the final response (may be empty).
	EndReason string `json:"endReason,omitempty"`
}

// Sink receives state changes (the Wails layer turns them into events).
type Sink interface {
	CallState(Call)
	CallEnded(Call)
}

type Manager struct {
	eng  engine.SipEngine
	sink Sink

	mu    sync.Mutex
	calls map[engine.CallID]*Call
	order []engine.CallID
	// hangupLocal marks calls we ended, to tell cancel-by-caller from our own hangup.
	localEnd map[engine.CallID]Result
}

func NewManager(eng engine.SipEngine, sink Sink) *Manager {
	return &Manager{eng: eng, sink: sink, calls: map[engine.CallID]*Call{}, localEnd: map[engine.CallID]Result{}}
}

// Run consumes engine events until ctx is done.
func (m *Manager) Run(ctx context.Context) {
	ev, cancel := m.eng.Subscribe()
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			return
		case e, ok := <-ev:
			if !ok {
				return
			}
			m.Handle(e)
		}
	}
}

func (m *Manager) snapshot(c *Call) Call { return *c }

// Handle applies one engine event to the state machine.
func (m *Manager) Handle(e engine.Event) {
	m.mu.Lock()
	var notify []Call
	var ended []Call
	switch e.Kind {
	case engine.EvCallIncoming:
		c := &Call{ID: e.Call, Account: e.Account, Direction: "in", Remote: e.Remote, RemoteName: e.RemoteName, State: RingingIn, StartedAt: time.Now()}
		m.add(c)
		notify = append(notify, m.snapshot(c))
	case engine.EvCallRinging:
		if c := m.calls[e.Call]; c != nil && c.State == Dialing {
			c.State = RingingOut
			notify = append(notify, m.snapshot(c))
		}
	case engine.EvCallEstablished:
		if c := m.calls[e.Call]; c != nil && c.State != Active {
			now := time.Now()
			c.State, c.AnsweredAt = Active, &now
			// Foreground rule: answering/establishing holds any other active call.
			for _, o := range m.calls {
				if o.ID != c.ID && o.State == Active {
					o.State = Held
					notify = append(notify, m.snapshot(o))
					go m.eng.Hold(context.Background(), o.ID, true)
				}
			}
			notify = append(notify, m.snapshot(c))
		}
	case engine.EvCallHeld:
		if c := m.calls[e.Call]; c != nil && c.State == Active {
			c.State = Held
			notify = append(notify, m.snapshot(c))
		}
	case engine.EvCallResumed:
		if c := m.calls[e.Call]; c != nil && c.State == Held {
			c.State = Active
			notify = append(notify, m.snapshot(c))
		}
	case engine.EvCallRejected:
		ended = append(ended, Call{ID: e.Call, Account: e.Account, Direction: "in", Remote: e.Remote, RemoteName: e.RemoteName,
			State: Ended, StartedAt: time.Now(), Result: ResultRejected, EndCode: e.Code})
	case engine.EvCallForwarded:
		// Forwarded before ringing: record it without ever showing a ringing call.
		now := time.Now()
		ended = append(ended, Call{ID: e.Call, Account: e.Account, Direction: "in", Remote: e.Remote, RemoteName: e.RemoteName,
			State: Ended, StartedAt: now, Result: ResultForwarded, EndCode: 302})
	case engine.EvCallClosed:
		if c := m.calls[e.Call]; c != nil {
			c.State, c.EndCode, c.EndReason = Ended, e.Code, e.Reason
			c.Result = m.resultFor(c)
			delete(m.localEnd, c.ID)
			ended = append(ended, m.snapshot(c))
			m.remove(c.ID)
		}
	}
	m.mu.Unlock()
	for _, c := range notify {
		m.sink.CallState(c)
	}
	for _, c := range ended {
		m.sink.CallEnded(c)
	}
}

func (m *Manager) resultFor(c *Call) Result {
	if r, ok := m.localEnd[c.ID]; ok {
		return r
	}
	switch {
	case c.AnsweredAt == nil && c.Direction == "in" && c.EndCode == 302:
		return ResultForwarded
	case c.AnsweredAt != nil:
		return ResultAnswered
	case c.Direction == "in":
		return ResultMissed
	default:
		return ResultFailed
	}
}

func (m *Manager) add(c *Call) {
	m.calls[c.ID] = c
	m.order = append(m.order, c.ID)
}

func (m *Manager) remove(id engine.CallID) {
	delete(m.calls, id)
	for i, v := range m.order {
		if v == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
}

// List returns current calls in creation order.
func (m *Manager) List() []Call {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Call, 0, len(m.order))
	for _, id := range m.order {
		out = append(out, *m.calls[id])
	}
	return out
}

func (m *Manager) get(id engine.CallID) (*Call, error) {
	c := m.calls[id]
	if c == nil {
		return nil, ErrNoCall
	}
	return c, nil
}

// Dial normalizes the target and starts an outgoing call.
func (m *Manager) Dial(ctx context.Context, acc engine.AccountID, target string) (Call, error) {
	num := phone.Normalize(target)
	if num == "" {
		return Call{}, errors.New("empty number")
	}
	id, err := m.eng.Dial(ctx, acc, num)
	if err != nil {
		return Call{}, err
	}
	m.mu.Lock()
	c := &Call{ID: id, Account: acc, Direction: "out", Remote: num, State: Dialing, StartedAt: time.Now()}
	m.add(c)
	snap := m.snapshot(c)
	m.mu.Unlock()
	m.sink.CallState(snap)
	return snap, nil
}

func (m *Manager) Answer(ctx context.Context, id engine.CallID) error {
	m.mu.Lock()
	_, err := m.get(id)
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return m.eng.Answer(ctx, id)
}

func (m *Manager) Reject(ctx context.Context, id engine.CallID, code int) error {
	m.mu.Lock()
	_, err := m.get(id)
	if err == nil {
		m.localEnd[id] = ResultRejected
	}
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return m.eng.Reject(ctx, id, code)
}

func (m *Manager) Hangup(ctx context.Context, id engine.CallID) error {
	m.mu.Lock()
	c, err := m.get(id)
	if err == nil && c.AnsweredAt == nil && c.Direction == "out" {
		m.localEnd[id] = ResultFailed
	}
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return m.eng.Hangup(ctx, id)
}

func (m *Manager) Hold(ctx context.Context, id engine.CallID, on bool) error {
	m.mu.Lock()
	_, err := m.get(id)
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return m.eng.Hold(ctx, id, on)
}

func (m *Manager) Mute(ctx context.Context, id engine.CallID, on bool) error {
	m.mu.Lock()
	c, err := m.get(id)
	if err == nil {
		c.Muted = on
	}
	var snap Call
	if err == nil {
		snap = *c
	}
	m.mu.Unlock()
	if err != nil {
		return err
	}
	if err := m.eng.Mute(ctx, on); err != nil {
		return err
	}
	m.sink.CallState(snap)
	return nil
}

func (m *Manager) DTMF(ctx context.Context, id engine.CallID, digit rune) error {
	return m.eng.SendDTMF(ctx, id, digit)
}

func (m *Manager) TransferBlind(ctx context.Context, id engine.CallID, target string) error {
	num := phone.Normalize(target)
	if num == "" {
		return errors.New("empty number")
	}
	return m.eng.TransferBlind(ctx, id, num)
}
