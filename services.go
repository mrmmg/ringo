package main

import (
	"context"
	"errors"
	"sync"

	"github.com/example/softphone/internal/calls"
	"github.com/example/softphone/internal/engine"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func init() {
	application.RegisterEvent[calls.Call]("call:state")
	application.RegisterEvent[calls.Call]("call:ended")
}

// eventSink forwards call manager updates to the frontend event bus.
type eventSink struct {
	app     *application.App
	ringer  *AudioService
	desktop *Desktop
}

// ringing tracks calls that are currently ringing so the ringtone plays while
// at least one is, and stops as soon as the last one is answered/ended.
var ringing = struct {
	sync.Mutex
	ids map[engine.CallID]bool
}{ids: map[engine.CallID]bool{}}

func (s eventSink) track(c calls.Call, on bool) {
	if s.ringer == nil {
		return
	}
	ringing.Lock()
	before := len(ringing.ids)
	if on {
		ringing.ids[c.ID] = true
	} else {
		delete(ringing.ids, c.ID)
	}
	after := len(ringing.ids)
	ringing.Unlock()
	switch {
	case before == 0 && after > 0:
		s.ringer.StartRinging()
	case before > 0 && after == 0:
		s.ringer.StopRinging()
	}
}

func (s eventSink) CallState(c calls.Call) {
	if s.ringer != nil {
		if c.State == calls.RingingOut {
			s.ringer.StartRingback()
		} else {
			s.ringer.StopRingback()
		}
	}
	s.track(c, c.State == calls.RingingIn)
	if s.desktop != nil {
		s.desktop.OnCallState(c)
	}
	s.app.Event.Emit("call:state", c)
}
func (s eventSink) CallEnded(c calls.Call) {
	if s.ringer != nil {
		s.ringer.StopRingback()
	}
	s.track(c, false)
	if s.desktop != nil {
		s.desktop.OnCallEnded(c)
	}
	s.app.Event.Emit("call:ended", c)
}

// CallService is bound to the frontend (call_* commands).
type CallService struct {
	mgr    *calls.Manager
	mock   *engine.MockEngine // nil when the real SIP engine is in use
	active func() string      // id of the active account
}

func NewCallService(mgr *calls.Manager, mock *engine.MockEngine, active func() string) *CallService {
	return &CallService{mgr: mgr, mock: mock, active: active}
}

// Mode reports which engine is behind the UI: "sip" or "mock".
func (s *CallService) Mode() string {
	if s.mock != nil {
		return "mock"
	}
	return "sip"
}

func (s *CallService) List() []calls.Call { return s.mgr.List() }

func (s *CallService) Dial(target string) (calls.Call, error) {
	id := s.active()
	if id == "" {
		return calls.Call{}, errors.New("no active account: add one in Settings")
	}
	return s.mgr.Dial(context.Background(), engine.AccountID(id), target)
}

func (s *CallService) Answer(id string) error {
	return s.mgr.Answer(context.Background(), engine.CallID(id))
}

func (s *CallService) Reject(id string, code int) error {
	if code == 0 {
		code = 603
	}
	return s.mgr.Reject(context.Background(), engine.CallID(id), code)
}

func (s *CallService) Hangup(id string) error {
	return s.mgr.Hangup(context.Background(), engine.CallID(id))
}

func (s *CallService) Hold(id string, on bool) error {
	return s.mgr.Hold(context.Background(), engine.CallID(id), on)
}

func (s *CallService) Mute(id string, on bool) error {
	return s.mgr.Mute(context.Background(), engine.CallID(id), on)
}

func (s *CallService) DTMF(id string, digit string) error {
	r := []rune(digit)
	if len(r) != 1 {
		return errors.New("one digit expected")
	}
	return s.mgr.DTMF(context.Background(), engine.CallID(id), r[0])
}

func (s *CallService) TransferBlind(id string, target string) error {
	return s.mgr.TransferBlind(context.Background(), engine.CallID(id), target)
}

// SimulateIncoming exists for the mock engine only (dev builds).
func (s *CallService) SimulateIncoming(from string) {
	if s.mock != nil {
		s.mock.SimulateIncoming(engine.AccountID(s.active()), from)
	}
}
