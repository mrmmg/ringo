package gosip

import (
	"github.com/emiago/sipgo/sip"

	"github.com/example/softphone/internal/engine"
)

const (
	fwdAlways   = "always"
	fwdBusy     = "busy"
	fwdNoAnswer = "no_answer"
)

type forwarding struct {
	mode, target string
	secs         int
}

// SetForwarding configures client-side forwarding (works only while the app runs).
// mode: "" or "off" disables. target is a number/extension on the account's domain.
func (e *Engine) SetForwarding(mode, target string, secs int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if secs < 5 {
		secs = 5
	}
	e.fwd = forwarding{mode: mode, target: target, secs: secs}
}

func (e *Engine) fwdConfig() (string, string, int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.fwd.mode, e.fwd.target, e.fwd.secs
}

// SetNetwork sets the SIP UDP port (0 = automatic, applies on next start) and the
// RTP port range (applies to the next call).
func (e *Engine) SetNetwork(sipPort, rtpMin, rtpMax int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sipPort = sipPort
	if rtpMin >= 1024 && rtpMax > rtpMin {
		e.rtpMin, e.rtpMax = rtpMin, rtpMax
	}
}

// SetRegistrationExpiry sets the REGISTER expiry in seconds (applies to the next refresh).
func (e *Engine) SetRegistrationExpiry(secs int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if secs >= 60 && secs <= 3600 {
		e.RegExpiry = secs
	}
}

func (e *Engine) rtpRange() (int, int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.rtpMin, e.rtpMax
}

// forward answers a ringing incoming call with 302 Moved Temporarily.
func (e *Engine) forward(c *call, target string) {
	if c.ds == nil || !c.fwdSent.CompareAndSwap(false, true) {
		return
	}
	contact := &sip.ContactHeader{Address: sip.Uri{Scheme: "sip", User: target, Host: c.cfg.Domain}}
	_ = c.ds.Respond(302, "Moved Temporarily", nil, contact)
	e.end(c, 302, "Forwarded")
}

var _ = engine.EvCallForwarded

func (e *Engine) regExpiry() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.RegExpiry
}

type incomingAction int

const (
	actRing incomingAction = iota
	actReject
)

// decideIncoming is the pre-ring policy: do-not-disturb first, then call waiting.
func decideIncoming(dnd bool, dndCode int, callWaiting bool, activeCalls int) (incomingAction, int) {
	if dnd {
		if dndCode != 603 {
			dndCode = 486
		}
		return actReject, dndCode
	}
	if !callWaiting && activeCalls > 0 {
		return actReject, 486
	}
	return actRing, 0
}

// SetBehavior applies DND, call waiting and auto-answer (seconds, 0 = off).
func (e *Engine) SetBehavior(dnd bool, dndCode int, callWaiting bool, autoAnswerSecs int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.dnd, e.dndCode, e.callWait = dnd, dndCode, callWaiting
	if autoAnswerSecs < 0 {
		autoAnswerSecs = 0
	}
	e.autoAns = autoAnswerSecs
}

func (e *Engine) autoAnswerSecs() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.autoAns
}
