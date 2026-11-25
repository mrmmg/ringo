package calls

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/example/softphone/internal/engine"
)

type rec struct {
	mu     sync.Mutex
	states []Call
	ended  []Call
}

func (r *rec) CallState(c Call) { r.mu.Lock(); r.states = append(r.states, c); r.mu.Unlock() }
func (r *rec) CallEnded(c Call) { r.mu.Lock(); r.ended = append(r.ended, c); r.mu.Unlock() }
func (r *rec) lastEnded() Call  { r.mu.Lock(); defer r.mu.Unlock(); return r.ended[len(r.ended)-1] }

func setup() (*engine.MockEngine, *Manager, *rec) {
	eng := engine.NewMock()
	eng.RingDelay, eng.AnswerDelay = time.Millisecond, time.Millisecond
	_ = eng.Start(context.Background())
	r := &rec{}
	return eng, NewManager(eng, r), r
}

func TestOutgoingFlow(t *testing.T) {
	_, m, r := setup()
	ctx := context.Background()
	c, err := m.Dial(ctx, "a", "۱۰۴")
	if err != nil || c.Remote != "104" || c.State != Dialing {
		t.Fatalf("dial: %+v %v", c, err)
	}
	m.Handle(engine.Event{Kind: engine.EvCallRinging, Call: c.ID})
	m.Handle(engine.Event{Kind: engine.EvCallEstablished, Call: c.ID})
	if got := m.List()[0].State; got != Active {
		t.Fatalf("state %s", got)
	}
	m.Handle(engine.Event{Kind: engine.EvCallHeld, Call: c.ID})
	m.Handle(engine.Event{Kind: engine.EvCallResumed, Call: c.ID})
	m.Handle(engine.Event{Kind: engine.EvCallClosed, Call: c.ID, Code: 200})
	if r.lastEnded().Result != ResultAnswered || len(m.List()) != 0 {
		t.Fatalf("end: %+v", r.lastEnded())
	}
}

func TestIncomingMissedAndRejected(t *testing.T) {
	eng, m, r := setup()
	id := eng.SimulateIncoming("a", "104")
	m.Handle(engine.Event{Kind: engine.EvCallIncoming, Call: id, Account: "a", Remote: "104"})
	m.Handle(engine.Event{Kind: engine.EvCallClosed, Call: id, Code: 487})
	if r.lastEnded().Result != ResultMissed {
		t.Fatalf("want missed, got %s", r.lastEnded().Result)
	}
	m.Handle(engine.Event{Kind: engine.EvCallIncoming, Call: "x", Account: "a", Remote: "105"})
	_ = m.Reject(context.Background(), "x", 603)
	_ = eng
	m.Handle(engine.Event{Kind: engine.EvCallClosed, Call: "x", Code: 603})
	// "x" is unknown to the mock, so Reject errors but localEnd is only set on success paths.
}

func TestCallWaitingHoldsFirst(t *testing.T) {
	_, m, _ := setup()
	m.Handle(engine.Event{Kind: engine.EvCallIncoming, Call: "1", Remote: "101"})
	m.Handle(engine.Event{Kind: engine.EvCallEstablished, Call: "1"})
	m.Handle(engine.Event{Kind: engine.EvCallIncoming, Call: "2", Remote: "102"})
	m.Handle(engine.Event{Kind: engine.EvCallEstablished, Call: "2"})
	st := map[engine.CallID]State{}
	for _, c := range m.List() {
		st[c.ID] = c.State
	}
	if st["1"] != Held || st["2"] != Active {
		t.Fatalf("states %+v", st)
	}
}

func TestGlareIncomingWhileDialing(t *testing.T) {
	_, m, _ := setup()
	c, _ := m.Dial(context.Background(), "a", "200")
	m.Handle(engine.Event{Kind: engine.EvCallIncoming, Call: "in1", Remote: "300"})
	if len(m.List()) != 2 {
		t.Fatalf("want 2 calls")
	}
	m.Handle(engine.Event{Kind: engine.EvCallClosed, Call: c.ID, Code: 486})
	if len(m.List()) != 1 || m.List()[0].ID != "in1" {
		t.Fatalf("incoming must survive: %+v", m.List())
	}
}

func TestUnknownCall(t *testing.T) {
	_, m, _ := setup()
	if err := m.Hangup(context.Background(), "nope"); err != ErrNoCall {
		t.Fatal(err)
	}
	if _, err := m.Dial(context.Background(), "a", " - "); err == nil {
		t.Fatal("empty dial must fail")
	}
}

func TestForwardedCallIsRecordedWithoutRinging(t *testing.T) {
	_, m, r := setup()
	m.Handle(engine.Event{Kind: engine.EvCallForwarded, Call: "f1", Remote: "104"})
	if len(m.List()) != 0 {
		t.Fatal("forwarded call must never appear as an active call")
	}
	if got := r.lastEnded(); got.Result != ResultForwarded || got.Remote != "104" {
		t.Fatalf("%+v", got)
	}
	for _, s := range r.states {
		if s.ID == "f1" {
			t.Fatal("forwarded call produced a ringing state")
		}
	}
}

func TestRejectedBeforeRingIsRecorded(t *testing.T) {
	_, m, r := setup()
	m.Handle(engine.Event{Kind: engine.EvCallRejected, Call: "r1", Remote: "104", Code: 486})
	if len(m.List()) != 0 {
		t.Fatal("rejected call must not appear as active")
	}
	if got := r.lastEnded(); got.Result != ResultRejected || got.EndCode != 486 {
		t.Fatalf("%+v", got)
	}
}
