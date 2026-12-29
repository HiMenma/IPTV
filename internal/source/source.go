// Package source loads channels from every supported playlist type behind a
// single entry point: M3U over HTTP, local M3U files, Xtream Codes accounts and
// direct stream links.
package source

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"iptvplayer/internal/m3u"
	"iptvplayer/internal/model"
	"iptvplayer/internal/xtream"
)

// Loader fetches and parses playlists. Fetch does network and file I/O and may
// take seconds, so callers run it on a goroutine rather than the UI thread.
type Loader struct {
	HTTP       *http.Client
	Xtream     *xtream.Client
	MaxRetries int
	RetryDelay time.Duration
	Now        func() time.Time
}

// Result is a freshly loaded playlist together with metadata to record on the
// configuration.
type Result struct {
	Channels       []model.Channel
	LastRefreshed  string
	ExpirationDate string
	AccountStatus  string
}

// NewLoader returns a loader with a 30 second HTTP timeout and the legacy
// retry policy (three retries, two seconds apart).
func NewLoader() *Loader {
	hc := &http.Client{Timeout: 30 * time.Second}
	return &Loader{
		HTTP:       hc,
		Xtream:     xtream.NewClient(hc),
		MaxRetries: 3,
		RetryDelay: 2 * time.Second,
		Now:        time.Now,
	}
}

// ParseLocal reads and parses a local M3U file.
func (l *Loader) ParseLocal(path, configID string) ([]model.Channel, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("File path cannot be empty")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Failed to read playlist file: %w", err)
	}
	return m3u.Parse(string(data), configID)
}

// Fetch loads cfg from its source. It does not touch the database; the caller
// decides whether to cache the returned channels.
func (l *Loader) Fetch(ctx context.Context, cfg model.Configuration) (Result, error) {
	creds, err := model.DecodeCredentials(cfg.Credentials)
	if err != nil {
		return Result{}, fmt.Errorf("Invalid credentials: %w", err)
	}
	now := l.now()

	switch cfg.Type {
	case model.ConfigM3ULocal:
		channels, err := l.ParseLocal(creds.FilePath, cfg.ID)
		if err != nil {
			return Result{}, err
		}
		return Result{Channels: channels, LastRefreshed: model.FormatTimestamp(now)}, nil

	case model.ConfigM3UNetwork:
		body, err := l.getWithRetry(ctx, creds.URL)
		if err != nil {
			return Result{}, err
		}
		channels, err := m3u.Parse(string(body), cfg.ID)
		if err != nil {
			return Result{}, err
		}
		return Result{Channels: channels, LastRefreshed: model.FormatTimestamp(now)}, nil

	case model.ConfigDirectLink:
		if strings.TrimSpace(creds.URL) == "" {
			return Result{}, errors.New("URL cannot be empty")
		}
		channels := []model.Channel{{
			ID:        cfg.ID,
			Name:      cfg.Name,
			StreamURL: strings.TrimSpace(creds.URL),
			Category:  "Direct Link",
			ConfigID:  cfg.ID,
		}}
		return Result{Channels: channels, LastRefreshed: model.FormatTimestamp(now)}, nil

	case model.ConfigXtream:
		xc := xtream.Credentials{
			ServerURL: creds.ServerURL,
			Username:  creds.Username,
			Password:  creds.Password,
		}
		client := l.Xtream
		if client == nil {
			client = xtream.NewClient(l.HTTP)
		}
		info, err := client.GetAccount(ctx, xc)
		if err != nil {
			return Result{}, err
		}
		channels, err := client.GetChannels(ctx, xc, cfg.ID)
		if err != nil {
			return Result{}, err
		}
		res := Result{
			Channels:      channels,
			LastRefreshed: model.FormatTimestamp(now),
			AccountStatus: accountStatus(info, now),
		}
		if !info.Expiration.IsZero() {
			res.ExpirationDate = model.FormatTimestamp(info.Expiration)
		}
		return res, nil

	default:
		return Result{}, fmt.Errorf("Unsupported playlist type: %s", cfg.Type)
	}
}

func (l *Loader) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func (l *Loader) httpClient() *http.Client {
	if l.HTTP != nil {
		return l.HTTP
	}
	return http.DefaultClient
}

func (l *Loader) retryDelay() time.Duration {
	if l.RetryDelay > 0 {
		return l.RetryDelay
	}
	return 0
}

func (l *Loader) maxRetries() int {
	if l.MaxRetries < 0 {
		return 0
	}
	return l.MaxRetries
}

func accountStatus(info xtream.AccountInfo, now time.Time) string {
	if !info.Expiration.IsZero() && now.After(info.Expiration) {
		return "Expired"
	}
	if strings.EqualFold(info.Status, "active") {
		return "Active"
	}
	if info.Status != "" {
		return info.Status
	}
	if info.Auth {
		return "Active"
	}
	return "Unknown"
}

// httpError is a network failure with a safe user-facing message.
type httpError struct {
	message   string
	retryable bool
}

func (e *httpError) Error() string   { return e.message }
func (e *httpError) Retryable() bool { return e.retryable }

func isRetryable(err error) bool {
	var he *httpError
	return errors.As(err, &he) && he.retryable
}

func (l *Loader) getWithRetry(ctx context.Context, rawURL string) ([]byte, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("URL cannot be empty")
	}
	for attempt := 0; ; attempt++ {
		body, err := l.getOnce(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		if attempt >= l.maxRetries() || !isRetryable(err) {
			return nil, err
		}
		if !sleepContext(ctx, l.retryDelay()) {
			return nil, &httpError{message: "Failed to connect to server"}
		}
	}
}

func (l *Loader) getOnce(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, &httpError{message: "Failed to connect to server"}
	}
	resp, err := l.httpClient().Do(req)
	if err != nil {
		return nil, transportError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, statusError(resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, transportError(ctx, err)
	}
	return body, nil
}

func transportError(ctx context.Context, err error) *httpError {
	if ctx.Err() != nil && errors.Is(ctx.Err(), context.Canceled) {
		return &httpError{message: "Failed to connect to server"}
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() || errors.Is(err, context.DeadlineExceeded) {
		return &httpError{message: "Connection timeout", retryable: true}
	}
	return &httpError{message: "Failed to connect to server", retryable: true}
}

func statusError(status int) *httpError {
	switch {
	case status == http.StatusUnauthorized:
		return &httpError{message: "Unauthorized"}
	case status == http.StatusForbidden:
		return &httpError{message: "Forbidden"}
	case status == http.StatusNotFound:
		return &httpError{message: "Not Found"}
	case status >= 500:
		return &httpError{message: "Server Error", retryable: true}
	default:
		return &httpError{message: "Invalid server response", retryable: true}
	}
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
