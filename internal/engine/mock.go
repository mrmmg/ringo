package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrNotStarted = errors.New("engine not started")
	ErrNoSuchCall = errors.New("no such call")
)

// MockEngine simulates a PBX: outgoing calls ring, then connect.
type MockEngine struct {
	// RingDelay and AnswerDelay control the simulated timings.
	RingDelay   time.Duration
	AnswerDelay time.Duration

	mu      sync.Mutex
	started bool
	seq     int
	calls   map[CallID]*mockCall
	subs    map[int]chan Event
	subSeq  int
}

type mockCall struct {
	account AccountID
	closed  bool
}

func NewMock() *MockEngine {
	return &MockEngine{
		RingDelay:   400 * time.Millisecond,
		AnswerDelay: 1200 * time.Millisecond,
		calls:       map[CallID]*mockCall{},
		subs:        map[int]chan Event{},
	}
}

func (m *MockEngine) emit(e Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ch := range m.subs {
		select {
		case ch <- e:
		default:
		}
	}
}

func (m *MockEngine) Subscribe() (<-chan Event, func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.subSeq
	m.subSeq++
	ch := make(chan Event, 64)
	m.subs[id] = ch
	return ch, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if c, ok := m.subs[id]; ok {
			delete(m.subs, id)
			close(c)
		}
	}
}

func (m *MockEngine) Start(context.Context) error {
	m.mu.Lock()
	m.started = true
	m.mu.Unlock()
	return nil
}

func (m *MockEngine) Stop(context.Context) error {
	m.mu.Lock()
	m.started = false
	m.mu.Unlock()
	m.emit(Event{Kind: EvEngineExited})
	return nil
}

func (m *MockEngine) running() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.started {
		return ErrNotStarted
	}
	return nil
}

func (m *MockEngine) Register(_ context.Context, acc AccountConfig, secret string) error {
	if err := m.running(); err != nil {
		return err
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		if secret == "wrong" {
			m.emit(Event{Kind: EvRegistrationFailed, Account: acc.ID, Code: 403, Reason: "Forbidden"})
			return
		}
		m.emit(Event{Kind: EvRegistrationOK, Account: acc.ID})
	}()
	return nil
}

func (m *MockEngine) Unregister(_ context.Context, id AccountID) error {
	m.emit(Event{Kind: EvUnregistered, Account: id})
	return nil
}

func (m *MockEngine) newCall(acc AccountID) CallID {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	id := CallID(fmt.Sprintf("mock-%d", m.seq))
	m.calls[id] = &mockCall{account: acc}
	return id
}

func (m *MockEngine) Dial(_ context.Context, acc AccountID, target string) (CallID, error) {
	if err := m.running(); err != nil {
		return "", err
	}
	id := m.newCall(acc)
	go func() {
		time.Sleep(m.RingDelay)
		if m.isClosed(id) {
			return
		}
		if code, reason := mockFailure(target); code != 0 {
			time.Sleep(m.RingDelay)
			_ = m.close(id, code, reason)
			return
		}
		m.emit(Event{Kind: EvCallRinging, Account: acc, Call: id, Remote: target})
		time.Sleep(m.AnswerDelay)
		if m.isClosed(id) {
			return
		}
		m.emit(Event{Kind: EvCallEstablished, Account: acc, Call: id, Remote: target})
	}()
	return id, nil
}

// mockFailure picks a failure by the last digit of the dialed number so the
// UI can be tested: 9 busy, 8 unavailable, 7 declined, 6 not found.
func mockFailure(target string) (int, string) {
	if target == "" {
		return 0, ""
	}
	switch target[len(target)-1] {
	case '9':
		return 486, "Busy Here"
	case '8':
		return 480, "Temporarily Unavailable"
	case '7':
		return 603, "Decline"
	case '6':
		return 404, "Not Found"
	}
	return 0, ""
}

// SimulateIncoming injects an incoming call as if the PBX sent an INVITE.
func (m *MockEngine) SimulateIncoming(acc AccountID, from string) CallID {
	id := m.newCall(acc)
	m.emit(Event{Kind: EvCallIncoming, Account: acc, Call: id, Remote: from})
	return id
}

func (m *MockEngine) isClosed(id CallID) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.calls[id]
	return !ok || c.closed
}

func (m *MockEngine) close(id CallID, code int, reason string) error {
	m.mu.Lock()
	c, ok := m.calls[id]
	if !ok || c.closed {
		m.mu.Unlock()
		return ErrNoSuchCall
	}
	c.closed = true
	acc := c.account
	m.mu.Unlock()
	m.emit(Event{Kind: EvCallClosed, Account: acc, Call: id, Code: code, Reason: reason})
	return nil
}

func (m *MockEngine) Answer(_ context.Context, id CallID) error {
	m.mu.Lock()
	c, ok := m.calls[id]
	m.mu.Unlock()
	if !ok || c.closed {
		return ErrNoSuchCall
	}
	m.emit(Event{Kind: EvCallEstablished, Account: c.account, Call: id})
	return nil
}

func (m *MockEngine) Reject(_ context.Context, id CallID, code int) error {
	return m.close(id, code, "Rejected")
}

func (m *MockEngine) Hangup(_ context.Context, id CallID) error {
	return m.close(id, 200, "Normal")
}

func (m *MockEngine) Hold(_ context.Context, id CallID, on bool) error {
	m.mu.Lock()
	c, ok := m.calls[id]
	m.mu.Unlock()
	if !ok || c.closed {
		return ErrNoSuchCall
	}
	kind := EvCallResumed
	if on {
		kind = EvCallHeld
	}
	m.emit(Event{Kind: kind, Account: c.account, Call: id})
	return nil
}

func (m *MockEngine) Mute(context.Context, bool) error { return nil }

func (m *MockEngine) SendDTMF(_ context.Context, id CallID, d rune) error {
	if m.isClosed(id) {
		return ErrNoSuchCall
	}
	m.emit(Event{Kind: EvDTMF, Call: id, Digit: d})
	return nil
}

func (m *MockEngine) TransferBlind(ctx context.Context, id CallID, _ string) error {
	return m.Hangup(ctx, id)
}

func (m *MockEngine) SetAudioDevices(context.Context, *string, *string) error { return nil }

func (m *MockEngine) SetNAT(string, int) {}

func (m *MockEngine) SetAudioProcessing(bool, bool) {}
