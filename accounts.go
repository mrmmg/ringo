package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/example/softphone/internal/engine"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/zalando/go-keyring"
)

const keyringService = "softphone"

// Account mirrors the frontend type. The password is never part of it.
type Account struct {
	ID            string   `json:"id"`
	DisplayName   string   `json:"displayName"`
	Username      string   `json:"username"`
	AuthUsername  string   `json:"authUsername"`
	Domain        string   `json:"domain"`
	Port          int      `json:"port"`
	Transport     string   `json:"transport"`
	OutboundProxy string   `json:"outboundProxy"`
	RegExpiry     int      `json:"regExpiry"`
	Keepalive     int      `json:"keepalive"`
	StunServer    string   `json:"stunServer"`
	Srtp          bool     `json:"srtp"`
	Codecs        []string `json:"codecs"`
	DtmfMode      string   `json:"dtmfMode"`
	Enabled       bool     `json:"enabled"`
}

// RegStatus is sent to the UI on every registration change.
type RegStatus struct {
	Account string `json:"account"`
	State   string `json:"state"` // registering | ok | failed | disabled
	Reason  string `json:"reason,omitempty"`
	At      string `json:"at,omitempty"`
}

type accountFile struct {
	Active   string    `json:"active"`
	Accounts []Account `json:"accounts"`
}

func init() {
	application.RegisterEvent[RegStatus]("sip:registration")
}

// AccountService is bound to the frontend.
type AccountService struct {
	app *func() *application.App
	eng engine.SipEngine
	// path of the non-secret account list (passwords live in the OS keyring).
	path string

	// onStatus feeds the tray: state of the active account and its extension.
	onStatus func(state, who string)

	mu     sync.Mutex
	data   accountFile
	status map[string]RegStatus
}

func NewAccountService(eng engine.SipEngine, app func() *application.App) (*AccountService, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "softphone")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &AccountService{app: &app, eng: eng, path: filepath.Join(dir, "accounts.json"), status: map[string]RegStatus{}}
	if b, err := os.ReadFile(s.path); err == nil {
		_ = json.Unmarshal(b, &s.data)
	}
	return s, nil
}

func (s *AccountService) save() error {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *AccountService) emit(st RegStatus) {
	s.mu.Lock()
	s.status[st.Account] = st
	active, who := s.activeLocked(), ""
	for _, a := range s.data.Accounts {
		if a.ID == active {
			who = "Ext " + a.Username
		}
	}
	activeState := ""
	if active != "" {
		activeState = s.status[active].State
	}
	s.mu.Unlock()
	if s.onStatus != nil {
		s.onStatus(activeState, who)
	}
	if a := (*s.app)(); a != nil {
		a.Event.Emit("sip:registration", st)
	}
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *AccountService) List() []Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Never nil: a nil slice would reach the frontend as JSON null.
	return append([]Account{}, s.data.Accounts...)
}

func (s *AccountService) Active() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activeLocked()
}

func (s *AccountService) activeLocked() string {
	for _, a := range s.data.Accounts {
		if a.ID == s.data.Active && a.Enabled {
			return a.ID
		}
	}
	for _, a := range s.data.Accounts { // first enabled account is the fallback
		if a.Enabled {
			return a.ID
		}
	}
	return ""
}

func (s *AccountService) Statuses() map[string]RegStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]RegStatus, len(s.status))
	for k, v := range s.status {
		out[k] = v
	}
	return out
}

func validate(a Account) error {
	switch {
	case strings.TrimSpace(a.Username) == "":
		return errors.New("username is required")
	case strings.TrimSpace(a.Domain) == "":
		return errors.New("server/domain is required")
	case a.Port < 0 || a.Port > 65535:
		return errors.New("invalid port")
	}
	return nil
}

// Save creates (empty ID) or updates an account. An empty password on update
// keeps the stored one. Registration starts in the background.
func (s *AccountService) Save(a Account, password string) (Account, error) {
	a.Username, a.Domain = strings.TrimSpace(a.Username), strings.TrimSpace(a.Domain)
	if err := validate(a); err != nil {
		return Account{}, err
	}
	if a.Port == 0 {
		a.Port = 5060
	}
	if a.Transport == "" {
		a.Transport = "udp"
	}
	s.mu.Lock()
	if a.ID == "" {
		a.ID = newID()
		if password == "" {
			s.mu.Unlock()
			return Account{}, errors.New("password is required")
		}
		s.data.Accounts = append(s.data.Accounts, a)
	} else {
		found := false
		for i := range s.data.Accounts {
			if s.data.Accounts[i].ID == a.ID {
				s.data.Accounts[i], found = a, true
			}
		}
		if !found {
			s.mu.Unlock()
			return Account{}, errors.New("no such account")
		}
	}
	if password != "" {
		if err := keyring.Set(keyringService, "sip:"+a.ID, password); err != nil {
			s.mu.Unlock()
			return Account{}, errors.New("cannot store password in the OS keyring: " + err.Error())
		}
	}
	if s.data.Active == "" {
		s.data.Active = a.ID
	}
	err := s.save()
	s.mu.Unlock()
	if err != nil {
		return Account{}, err
	}
	go s.register(a)
	return a, nil
}

func (s *AccountService) Delete(id string) error {
	s.mu.Lock()
	kept := s.data.Accounts[:0]
	for _, a := range s.data.Accounts {
		if a.ID != id {
			kept = append(kept, a)
		}
	}
	s.data.Accounts = kept
	if s.data.Active == id {
		s.data.Active = ""
	}
	delete(s.status, id)
	err := s.save()
	s.mu.Unlock()
	_ = keyring.Delete(keyringService, "sip:"+id)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.eng.Unregister(ctx, engine.AccountID(id))
	return err
}

func (s *AccountService) SetActive(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.data.Accounts {
		if a.ID == id && a.Enabled {
			s.data.Active = id
			return s.save()
		}
	}
	return errors.New("no such enabled account")
}

func (s *AccountService) register(a Account) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if !a.Enabled {
		_ = s.eng.Unregister(ctx, engine.AccountID(a.ID))
		s.emit(RegStatus{Account: a.ID, State: "disabled"})
		return
	}
	s.emit(RegStatus{Account: a.ID, State: "registering"})
	secret, err := keyring.Get(keyringService, "sip:"+a.ID)
	if err != nil {
		s.emit(RegStatus{Account: a.ID, State: "failed", Reason: "password not found in keyring"})
		return
	}
	cfg := engine.AccountConfig{ID: engine.AccountID(a.ID), Username: a.Username, Domain: a.Domain, Port: a.Port, Transport: a.Transport}
	if err := s.eng.Register(ctx, cfg, secret); err != nil {
		s.emit(RegStatus{Account: a.ID, State: "failed", Reason: err.Error()})
	}
	// Success is reported through the engine event stream (see Watch).
}

// Start registers every enabled account and mirrors engine registration events to the UI.
func (s *AccountService) start(ctx context.Context) {
	ev, cancel := s.eng.Subscribe()
	go func() {
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-ev:
				if !ok {
					return
				}
				id := string(e.Account)
				switch e.Kind {
				case engine.EvRegistrationOK:
					s.emit(RegStatus{Account: id, State: "ok", At: time.Now().Format(time.RFC3339)})
				case engine.EvRegistrationFailed:
					s.emit(RegStatus{Account: id, State: "failed", Reason: e.Reason})
				}
			}
		}
	}()
	for _, a := range s.List() {
		go s.register(a)
	}
}
