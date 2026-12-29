// Package xtream talks to the Xtream Codes player API.
package xtream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"iptvplayer/internal/idutil"
	"iptvplayer/internal/model"
)

// ErrorKind classifies errors returned by the Xtream client.
type ErrorKind string

const (
	KindTimeout         ErrorKind = "timeout"
	KindConnection      ErrorKind = "connection"
	KindUnauthorized    ErrorKind = "unauthorized"
	KindForbidden       ErrorKind = "forbidden"
	KindNotFound        ErrorKind = "notFound"
	KindServer          ErrorKind = "serverError"
	KindInvalidResponse ErrorKind = "invalidResponse"
	KindAuthFailed      ErrorKind = "authenticationFailed"
	KindFetchChannels   ErrorKind = "fetchChannels"
)

// Error is a network or protocol failure with a user-facing message. Messages
// never contain credentials or the request URL.
type Error struct {
	Kind       ErrorKind
	Message    string
	StatusCode int
	retryable  bool
}

func (e *Error) Error() string { return e.Message }

// Retryable reports whether the request may be retried. Authentication,
// permission, missing-resource and malformed-response errors are final;
// transport errors and other HTTP failures are retried.
func (e *Error) Retryable() bool { return e.retryable }

// IsRetryable reports whether err is a retryable Xtream error. Other errors
// are never retried.
func IsRetryable(err error) bool {
	var xe *Error
	if errors.As(err, &xe) {
		return xe.retryable
	}
	return false
}

// Credentials are the server URL, username and password of an Xtream account.
type Credentials struct {
	ServerURL string
	Username  string
	Password  string
}

// AccountInfo is the user_info section of player_api.php.
type AccountInfo struct {
	Auth              bool
	Status            string
	Expiration        time.Time
	MaxConnections    string
	ActiveConnections string
	Message           string
}

// Client is an Xtream Codes API client. The zero value is not ready; use
// NewClient. HTTP calls may be made from any goroutine.
type Client struct {
	HTTP       *http.Client
	MaxRetries int
	RetryDelay time.Duration
}

// NewClient returns a client with the legacy retry policy: three retries with
// a two second delay after a retryable failure.
func NewClient(hc *http.Client) *Client {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{HTTP: hc, MaxRetries: 3, RetryDelay: 2 * time.Second}
}

// Endpoint builds a player_api.php URL. ServerURL is used verbatim (the legacy
// client did not normalize trailing slashes); username and password are query
// escaped in the API request.
func Endpoint(creds Credentials, action string) string {
	u := creds.ServerURL + "/player_api.php?username=" + url.QueryEscape(creds.Username) +
		"&password=" + url.QueryEscape(creds.Password)
	if action != "" {
		u += "&action=" + url.QueryEscape(action)
	}
	return u
}

// GetAccount fetches and validates the account information. A missing or zero
// user_info.auth yields "Authentication failed".
func (c *Client) GetAccount(ctx context.Context, creds Credentials) (AccountInfo, error) {
	body, err := c.fetch(ctx, Endpoint(creds, ""))
	if err != nil {
		return AccountInfo{}, err
	}
	root, err := decodeObject(body)
	if err != nil {
		return AccountInfo{}, &Error{Kind: KindInvalidResponse, Message: "Invalid server response"}
	}
	userInfo, ok := root["user_info"].(map[string]any)
	if !ok {
		return AccountInfo{}, &Error{Kind: KindAuthFailed, Message: "Authentication failed"}
	}
	auth, present := userInfo["auth"]
	if !present || !truthyAuth(auth) {
		return AccountInfo{}, &Error{Kind: KindAuthFailed, Message: "Authentication failed"}
	}
	info := AccountInfo{
		Auth:              true,
		Status:            stringValue(userInfo["status"]),
		MaxConnections:    stringValue(userInfo["max_connections"]),
		ActiveConnections: stringValue(userInfo["active_cons"]),
		Message:           stringValue(userInfo["message"]),
	}
	info.Expiration = parseExpiration(userInfo["exp_date"])
	return info, nil
}

// GetChannels fetches live categories and live streams. It returns the live
// streams in server order, with category names resolved from the category
// list and stream URLs in the Xtream /live/username/password/id.m3u8 form.
func (c *Client) GetChannels(ctx context.Context, creds Credentials, configID string) ([]model.Channel, error) {
	catBody, err := c.fetch(ctx, Endpoint(creds, "get_live_categories"))
	if err != nil {
		return nil, err
	}
	catArray, err := decodeArray(catBody)
	if err != nil {
		return nil, &Error{Kind: KindFetchChannels, Message: "Failed to fetch channels"}
	}
	categories := make(map[string]string, len(catArray))
	for _, item := range catArray {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id := stringValue(m["category_id"])
		if id == "" {
			continue
		}
		categories[id] = stringValue(m["category_name"])
	}

	streamBody, err := c.fetch(ctx, Endpoint(creds, "get_live_streams"))
	if err != nil {
		return nil, err
	}
	streamArray, err := decodeArray(streamBody)
	if err != nil {
		return nil, &Error{Kind: KindFetchChannels, Message: "Failed to fetch channels"}
	}

	channels := make([]model.Channel, 0, len(streamArray))
	for _, item := range streamArray {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		streamID := stringValue(m["stream_id"])
		if streamID == "" {
			continue
		}
		name := stringValue(m["name"])
		if name == "" {
			name = "Unknown Channel"
		}
		logo := stringValue(m["stream_icon"])
		if logo == "" {
			logo = stringValue(m["logo"])
		}
		category := categories[stringValue(m["category_id"])]
		streamURL := creds.ServerURL + "/live/" + creds.Username + "/" + creds.Password + "/" + streamID + ".m3u8"
		channels = append(channels, model.Channel{
			ID:        idutil.NewV5(idutil.NamespaceDNS, configID+":"+streamID),
			Name:      name,
			StreamURL: streamURL,
			LogoURL:   logo,
			Category:  category,
			ConfigID:  configID,
		})
	}
	return channels, nil
}

// fetch performs a GET with the legacy retry policy: transport errors and HTTP
// failures other than 401, 403 and 404 are attempted up to MaxRetries extra
// times, RetryDelay apart.
func (c *Client) fetch(ctx context.Context, rawURL string) ([]byte, error) {
	maxRetries := c.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}
	for attempt := 0; ; attempt++ {
		body, err := c.fetchOnce(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		if attempt >= maxRetries || !IsRetryable(err) {
			return nil, err
		}
		if !sleepContext(ctx, c.RetryDelay) {
			return nil, &Error{Kind: KindConnection, Message: "Failed to connect to server"}
		}
	}
}

func (c *Client) fetchOnce(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, &Error{Kind: KindConnection, Message: "Failed to connect to server"}
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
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

func transportError(ctx context.Context, err error) *Error {
	if ctx.Err() != nil && errors.Is(ctx.Err(), context.Canceled) {
		return &Error{Kind: KindConnection, Message: "Failed to connect to server"}
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() || errors.Is(err, context.DeadlineExceeded) {
		return &Error{Kind: KindTimeout, Message: "Connection timeout", retryable: true}
	}
	return &Error{Kind: KindConnection, Message: "Failed to connect to server", retryable: true}
}

func statusError(status int) *Error {
	switch {
	case status == http.StatusUnauthorized:
		return &Error{Kind: KindUnauthorized, Message: "Unauthorized", StatusCode: status}
	case status == http.StatusForbidden:
		return &Error{Kind: KindForbidden, Message: "Forbidden", StatusCode: status}
	case status == http.StatusNotFound:
		return &Error{Kind: KindNotFound, Message: "Not Found", StatusCode: status}
	case status >= 500:
		return &Error{Kind: KindServer, Message: "Server Error", StatusCode: status, retryable: true}
	default:
		// Legacy retried every HTTP failure except 401, 403 and 404.
		return &Error{Kind: KindInvalidResponse, Message: "Invalid server response", StatusCode: status, retryable: true}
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

func decodeObject(body []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected JSON object")
	}
	return obj, nil
}

func decodeArray(body []byte) ([]any, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("expected JSON array")
	}
	return arr, nil
}

func truthyAuth(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		s := strings.TrimSpace(strings.ToLower(x))
		return s != "" && s != "0" && s != "false"
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i != 0
		}
		if f, err := x.Float64(); err == nil {
			return f != 0
		}
		return false
	case float64:
		return x != 0
	case int:
		return x != 0
	case int64:
		return x != 0
	}
	return false
}

func parseExpiration(v any) time.Time {
	switch x := v.(type) {
	case nil:
		return time.Time{}
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return epochTime(i)
		}
		if f, err := x.Float64(); err == nil {
			return epochTime(int64(f))
		}
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return time.Time{}
		}
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return epochTime(i)
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return epochTime(int64(f))
		}
	case float64:
		return epochTime(int64(x))
	case int64:
		return epochTime(x)
	case int:
		return epochTime(int64(x))
	}
	return time.Time{}
}

func epochTime(sec int64) time.Time {
	if sec <= 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0)
}

func stringValue(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case bool:
		if x {
			return "1"
		}
		return "0"
	}
	return ""
}
