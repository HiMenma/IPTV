// Package model holds the data types shared by storage, playlist parsers and
// the user interface.
package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// ConfigType is the kind of playlist a configuration describes.
type ConfigType string

const (
	ConfigXtream     ConfigType = "xtream"
	ConfigM3UNetwork ConfigType = "m3uNetwork"
	ConfigM3ULocal   ConfigType = "m3uLocal"
	ConfigDirectLink ConfigType = "directLink"
)

// ParseConfigType validates a configuration type string. Unknown values are
// rejected, as they were by the legacy Dart model.
func ParseConfigType(s string) (ConfigType, error) {
	t := ConfigType(s)
	switch t {
	case ConfigXtream, ConfigM3UNetwork, ConfigM3ULocal, ConfigDirectLink:
		return t, nil
	}
	return "", fmt.Errorf("unknown configuration type: %q", s)
}

// Label returns the human readable name of a configuration type.
func (t ConfigType) Label() string {
	switch t {
	case ConfigXtream:
		return "Xtream Codes"
	case ConfigM3UNetwork:
		return "M3U URL"
	case ConfigM3ULocal:
		return "M3U File"
	case ConfigDirectLink:
		return "Direct Link"
	}
	return string(t)
}

// Configuration is a saved playlist source. Credentials is a JSON object
// whose shape depends on Type (see Credentials).
type Configuration struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Type           ConfigType `json:"type"`
	Credentials    string     `json:"credentials"`
	CreatedAt      string     `json:"createdAt"`
	UpdatedAt      string     `json:"updatedAt"`
	OrderIndex     int        `json:"orderIndex"`
	LastRefreshed  string     `json:"lastRefreshed,omitempty"`
	ExpirationDate string     `json:"expirationDate,omitempty"`
	AccountStatus  string     `json:"accountStatus,omitempty"`
}

// Credentials is the decoded form of Configuration.Credentials. Only the
// fields belonging to the configuration's type are kept when encoding.
type Credentials struct {
	ServerURL string `json:"serverUrl,omitempty"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	URL       string `json:"url,omitempty"`
	FilePath  string `json:"filePath,omitempty"`
}

// Channel is a single playable entry. IDs are derived deterministically from
// the configuration and stream so favorites and history survive refreshes.
type Channel struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StreamURL string `json:"streamUrl"`
	LogoURL   string `json:"logoUrl,omitempty"`
	Category  string `json:"category,omitempty"`
	ConfigID  string `json:"configId"`
}

// Favorite records a channel marked as favorite.
type Favorite struct {
	ChannelID string `json:"channelId"`
	AddedAt   string `json:"addedAt"`
}

// HistoryEntry is a channel joined with when it was last watched.
type HistoryEntry struct {
	Channel   Channel
	WatchedAt string
}

// EncodeCredentials normalizes the fields for the type (trimming surrounding
// space everywhere except a local file path) and renders the JSON stored in
// Configuration.Credentials.
func EncodeCredentials(t ConfigType, c Credentials) (string, error) {
	var out Credentials
	switch t {
	case ConfigXtream:
		out = Credentials{
			ServerURL: strings.TrimSpace(c.ServerURL),
			Username:  strings.TrimSpace(c.Username),
			Password:  strings.TrimSpace(c.Password),
		}
	case ConfigM3UNetwork, ConfigDirectLink:
		out = Credentials{URL: strings.TrimSpace(c.URL)}
	case ConfigM3ULocal:
		out = Credentials{FilePath: c.FilePath}
	default:
		return "", fmt.Errorf("unknown configuration type: %q", t)
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DecodeCredentials parses the JSON object stored in Configuration.Credentials.
func DecodeCredentials(raw string) (Credentials, error) {
	var c Credentials
	if strings.TrimSpace(raw) == "" {
		return c, errors.New("empty credentials")
	}
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return c, fmt.Errorf("decode credentials: %w", err)
	}
	return c, nil
}

// Validation limits from the legacy validators.
const (
	MinNameLength = 1
	MaxNameLength = 100
)

// ValidateConfigurationName checks a playlist name.
func ValidateConfigurationName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("Configuration name cannot be empty")
	}
	n := utf8.RuneCountInString(strings.TrimSpace(name))
	if n < MinNameLength {
		return errors.New("Configuration name is too short")
	}
	if n > MaxNameLength {
		return fmt.Errorf("Configuration name must be %d characters or less", MaxNameLength)
	}
	return nil
}

// ValidateURL checks that raw is an absolute http(s) URL with a host.
func ValidateURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return errors.New("URL cannot be empty")
	}
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		return errors.New("URL must start with http:// or https://")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return errors.New("Invalid URL format")
	}
	if u.Host == "" {
		return errors.New("Invalid URL: missing host")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("URL must use http or https protocol")
	}
	if strings.Contains(u.Host, " ") {
		return errors.New("Invalid URL: host cannot contain spaces")
	}
	return nil
}

// ValidateConfiguration validates a configuration's name and credentials,
// returning the first error in the same order as the legacy form.
func ValidateConfiguration(name string, t ConfigType, c Credentials) error {
	if err := ValidateConfigurationName(name); err != nil {
		return err
	}
	switch t {
	case ConfigXtream:
		if err := ValidateURL(c.ServerURL); err != nil {
			return err
		}
		if strings.TrimSpace(c.Username) == "" {
			return errors.New("Username is required")
		}
		if strings.TrimSpace(c.Password) == "" {
			return errors.New("Password is required")
		}
		return nil
	case ConfigM3UNetwork, ConfigDirectLink:
		return ValidateURL(c.URL)
	case ConfigM3ULocal:
		if strings.TrimSpace(c.FilePath) == "" {
			return errors.New("File path cannot be empty")
		}
		return nil
	default:
		return fmt.Errorf("unknown configuration type: %q", t)
	}
}

// TimestampFormat is how the Go player stores timestamps in SQLite.
const TimestampFormat = time.RFC3339Nano

// FormatTimestamp renders t in the storage format, in UTC.
func FormatTimestamp(t time.Time) string {
	return t.UTC().Format(TimestampFormat)
}

// ParseTimestamp accepts the timestamps written by the Go player (RFC 3339)
// and the local ISO 8601 strings written by the Flutter player.
func ParseTimestamp(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, errors.New("empty timestamp")
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	var lastErr error
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		} else {
			lastErr = err
		}
	}
	return time.Time{}, lastErr
}

var monthNames = [...]string{
	"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}

// FormatRelativeTime formats a past timestamp for the history list, matching
// the legacy rules: future times are "Just now", then minutes, hours,
// "Yesterday" and finally "Jan 2, 2006".
func FormatRelativeTime(timestamp string, now time.Time) string {
	t, err := ParseTimestamp(timestamp)
	if err != nil {
		return "Just now"
	}
	diff := now.Sub(t)
	if diff < 0 || diff < time.Minute {
		return "Just now"
	}
	if mins := int(diff / time.Minute); mins < 60 {
		return fmt.Sprintf("%d min ago", mins)
	}
	if hours := int(diff / time.Hour); hours < 24 {
		return fmt.Sprintf("%d hr ago", hours)
	}
	if days := int(diff / (24 * time.Hour)); days < 2 {
		return "Yesterday"
	}
	return fmt.Sprintf("%s %d, %d", monthNames[t.Month()-1], t.Day(), t.Year())
}

// FormatDate renders a stored timestamp as a short calendar date, keeping the
// original string if it cannot be parsed.
func FormatDate(timestamp string) string {
	t, err := ParseTimestamp(timestamp)
	if err != nil {
		return timestamp
	}
	return fmt.Sprintf("%s %d, %d", monthNames[t.Month()-1], t.Day(), t.Year())
}
