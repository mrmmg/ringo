package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxSyncBytes = 5 << 20

// SyncService downloads remote contact CSVs. Merging (add-only) happens in the
// frontend with the same preview/dedupe code as the manual CSV import.
type SyncService struct{ set *SettingsService }

func NewSyncService(set *SettingsService) *SyncService { return &SyncService{set: set} }

func (s *SyncService) source(id string) (SyncSource, error) {
	for _, x := range s.set.current().SyncSources {
		if x.ID == id {
			return x, nil
		}
	}
	return SyncSource{}, errors.New("unknown sync source")
}

// Fetch returns the CSV text of a source and records the outcome.
func (s *SyncService) Fetch(id string) (string, error) {
	src, err := s.source(id)
	if err != nil {
		return "", err
	}
	text, err := fetchCSV(context.Background(), src)
	status := "ok"
	if err != nil {
		status = err.Error()
	}
	s.set.recordSync(id, status)
	return text, err
}

func fetchCSV(ctx context.Context, src SyncSource) (string, error) {
	u, err := url.Parse(src.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("URL must start with http:// or https://")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return "", err
	}
	switch src.Auth {
	case "bearer":
		req.Header.Set("Authorization", "Bearer "+src.Secret)
	case "basic":
		user, pass, _ := strings.Cut(src.Secret, ":")
		req.SetBasicAuth(user, pass)
	}
	client := &http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		if r.URL.Scheme != "https" && via[0].URL.Scheme == "https" {
			return errors.New("refusing redirect from https to http")
		}
		if r.URL.Host != via[0].URL.Host { // never leak credentials to another host
			r.Header.Del("Authorization")
		}
		return nil
	}}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server answered %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxSyncBytes+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxSyncBytes {
		return "", errors.New("file larger than 5 MB")
	}
	return string(b), nil
}
