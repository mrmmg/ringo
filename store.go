package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// StoreService persists the contacts and history lists as JSON files.
// The frontend owns the logic (search, dedupe, grouping); this only keeps the data.
type StoreService struct {
	dir string
	mu  sync.Mutex
}

func NewStoreService(dir string) *StoreService {
	d := filepath.Join(dir, "data")
	_ = os.MkdirAll(d, 0o700)
	return &StoreService{dir: d}
}

const maxStoreBytes = 20 << 20

var storeNames = map[string]bool{"contacts": true, "history": true}

// Load returns the saved JSON array, or "[]" when nothing was saved yet.
func (s *StoreService) Load(name string) (string, error) {
	if !storeNames[name] {
		return "", errors.New("unknown store")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(filepath.Join(s.dir, name+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return "[]", nil
	}
	if err != nil {
		return "", err
	}
	var probe []json.RawMessage
	if json.Unmarshal(b, &probe) != nil {
		return "[]", nil // corrupt file: start empty rather than crash the UI
	}
	return string(b), nil
}

// Save replaces the stored list. The payload must be a JSON array.
func (s *StoreService) Save(name, data string) error {
	if !storeNames[name] {
		return errors.New("unknown store")
	}
	if len(data) > maxStoreBytes {
		return errors.New("data too large")
	}
	var probe []json.RawMessage
	if err := json.Unmarshal([]byte(data), &probe); err != nil {
		return errors.New("data must be a JSON array")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := filepath.Join(s.dir, name+".json")
	if err := os.WriteFile(p+".tmp", []byte(data), 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}
