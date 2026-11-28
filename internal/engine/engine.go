// Package engine defines the SIP engine abstraction. The desktop build will
// implement it with a baresip sidecar; until then MockEngine stands in.
package engine

import "context"

type AccountID string
type CallID string

type AccountConfig struct {
	ID        AccountID
	Username  string
	Domain    string
	Port      int
	Transport string
}

type EventKind string

const (
	EvRegistrationOK     EventKind = "registration_ok"
	EvRegistrationFailed EventKind = "registration_failed"
	EvUnregistered       EventKind = "unregistered"
	EvCallIncoming       EventKind = "call_incoming"
	EvCallRinging        EventKind = "call_ringing"
	EvCallEstablished    EventKind = "call_established"
	EvCallHeld           EventKind = "call_held"
	EvCallResumed        EventKind = "call_resumed"
	EvCallClosed         EventKind = "call_closed"
	EvCallForwarded      EventKind = "call_forwarded"
	EvCallRejected       EventKind = "call_rejected" // refused before ringing (DND, call waiting off)
	EvDTMF               EventKind = "dtmf"
	EvEngineExited       EventKind = "engine_exited"
)

type Event struct {
	Kind    EventKind
	Account AccountID
	Call    CallID
	Remote  string
	// RemoteName is the caller name the provider or PBX put in the INVITE
	// (P-Asserted-Identity, else the From display name). Empty when absent.
	RemoteName string
	Code       int
	Reason     string
	Digit      rune
}

type SipEngine interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Register(ctx context.Context, acc AccountConfig, secret string) error
	Unregister(ctx context.Context, id AccountID) error
	Dial(ctx context.Context, id AccountID, target string) (CallID, error)
	Answer(ctx context.Context, id CallID) error
	Reject(ctx context.Context, id CallID, code int) error
	Hangup(ctx context.Context, id CallID) error
	Hold(ctx context.Context, id CallID, on bool) error
	Mute(ctx context.Context, on bool) error
	SendDTMF(ctx context.Context, id CallID, digit rune) error
	TransferBlind(ctx context.Context, id CallID, target string) error
	SetAudioDevices(ctx context.Context, input, output *string) error
	// SetNAT configures the STUN server (host[:port], empty = off) and the DSCP
	// value stamped on outgoing media (0 = off).
	SetNAT(stun string, dscp int)
	// SetAudioProcessing toggles the microphone-side DSP chain.
	SetAudioProcessing(noise, agc bool)
	Subscribe() (events <-chan Event, cancel func())
}
