package source

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"iptvplayer/internal/m3u"
	"iptvplayer/internal/model"
	"iptvplayer/internal/xtream"
)

func testLoader(hc *http.Client) *Loader {
	l := NewLoader()
	l.HTTP = hc
	l.MaxRetries = 2
	l.RetryDelay = time.Millisecond
	l.Xtream = xtream.NewClient(hc)
	l.Xtream.MaxRetries = 2
	l.Xtream.RetryDelay = time.Millisecond
	return l
}

func networkConfig(t *testing.T, id, rawURL string) model.Configuration {
	t.Helper()
	creds, err := model.EncodeCredentials(model.ConfigM3UNetwork, model.Credentials{URL: rawURL})
	if err != nil {
		t.Fatal(err)
	}
	return model.Configuration{ID: id, Name: "Net", Type: model.ConfigM3UNetwork, Credentials: creds}
}

func TestFetchM3UNetwork(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "#EXTM3U\n#EXTINF:-1 group-title=\"News\",One\nhttp://stream/1\n#EXTINF:-1,Two\nhttp://stream/2\n")
	}))
	defer srv.Close()
	cfg := networkConfig(t, "cfg-net", srv.URL+"/playlist.m3u")
	cfg.LastRefreshed = ""
	res, err := testLoader(srv.Client()).Fetch(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Channels) != 2 || res.Channels[0].Name != "One" || res.Channels[0].Category != "News" || res.Channels[0].ConfigID != "cfg-net" {
		t.Fatalf("unexpected channels: %+v", res.Channels)
	}
	if res.LastRefreshed == "" {
		t.Fatal("LastRefreshed should be set")
	}
	if _, err := model.ParseTimestamp(res.LastRefreshed); err != nil {
		t.Fatalf("LastRefreshed not parseable: %v", err)
	}
	if res.AccountStatus != "" || res.ExpirationDate != "" {
		t.Fatalf("unexpected M3U metadata: %+v", res)
	}
}

func TestFetchM3UNetworkRetriesServerError(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, "#EXTM3U\n#EXTINF:-1,One\nhttp://stream/1\n")
	}))
	defer srv.Close()
	cfg := networkConfig(t, "cfg", srv.URL)
	res, err := testLoader(srv.Client()).Fetch(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Channels) != 1 || requests != 2 {
		t.Fatalf("channels=%d requests=%d", len(res.Channels), requests)
	}
}

func TestFetchM3UNetworkUnauthorizedNotRetried(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	cfg := networkConfig(t, "cfg", srv.URL)
	_, err := testLoader(srv.Client()).Fetch(context.Background(), cfg)
	if err == nil || err.Error() != "Unauthorized" {
		t.Fatalf("err = %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
}

func TestFetchM3UNetworkInvalidContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "not a playlist")
	}))
	defer srv.Close()
	cfg := networkConfig(t, "cfg", srv.URL)
	_, err := testLoader(srv.Client()).Fetch(context.Background(), cfg)
	if !errors.Is(err, m3u.ErrMissingHeader) {
		t.Fatalf("err = %v, want ErrMissingHeader", err)
	}
}

func TestFetchM3ULocal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.m3u")
	content := "#EXTM3U\n#EXTINF:-1,Local One\nhttp://stream/1\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	creds, err := model.EncodeCredentials(model.ConfigM3ULocal, model.Credentials{FilePath: path})
	if err != nil {
		t.Fatal(err)
	}
	cfg := model.Configuration{ID: "local-1", Name: "Local", Type: model.ConfigM3ULocal, Credentials: creds}
	res, err := NewLoader().Fetch(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Channels) != 1 || res.Channels[0].Name != "Local One" || res.Channels[0].ID != "" && res.Channels[0].ID == "" {
		t.Fatalf("unexpected local channels: %+v", res.Channels)
	}
	if res.Channels[0].ConfigID != "local-1" || res.LastRefreshed == "" {
		t.Fatalf("unexpected local result: %+v", res)
	}

	// Missing file.
	missingCreds, _ := model.EncodeCredentials(model.ConfigM3ULocal, model.Credentials{FilePath: filepath.Join(t.TempDir(), "missing.m3u")})
	missing := model.Configuration{ID: "local-2", Name: "Missing", Type: model.ConfigM3ULocal, Credentials: missingCreds}
	if _, err := NewLoader().Fetch(context.Background(), missing); err == nil || !strings.Contains(err.Error(), "Failed to read playlist file") {
		t.Fatalf("missing file err = %v", err)
	}

	// Empty path.
	emptyCreds, _ := model.EncodeCredentials(model.ConfigM3ULocal, model.Credentials{FilePath: " "})
	empty := model.Configuration{ID: "local-3", Name: "Empty", Type: model.ConfigM3ULocal, Credentials: emptyCreds}
	if _, err := NewLoader().Fetch(context.Background(), empty); err == nil || err.Error() != "File path cannot be empty" {
		t.Fatalf("empty path err = %v", err)
	}
}

func TestFetchDirectLink(t *testing.T) {
	creds, _ := model.EncodeCredentials(model.ConfigDirectLink, model.Credentials{URL: "  http://cam/stream.m3u8  "})
	cfg := model.Configuration{ID: "direct-1", Name: "Front Door", Type: model.ConfigDirectLink, Credentials: creds}
	res, err := NewLoader().Fetch(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Channels) != 1 {
		t.Fatalf("got %d channels", len(res.Channels))
	}
	ch := res.Channels[0]
	if ch.ID != "direct-1" || ch.Name != "Front Door" || ch.StreamURL != "http://cam/stream.m3u8" || ch.Category != "Direct Link" || ch.ConfigID != "direct-1" {
		t.Fatalf("unexpected direct channel: %+v", ch)
	}
	if res.LastRefreshed == "" {
		t.Fatal("LastRefreshed should be set")
	}
}

func xtreamConfig(t *testing.T, id, serverURL string) model.Configuration {
	t.Helper()
	creds, err := model.EncodeCredentials(model.ConfigXtream, model.Credentials{
		ServerURL: serverURL, Username: "user", Password: "pass",
	})
	if err != nil {
		t.Fatal(err)
	}
	return model.Configuration{ID: id, Name: "Xtream", Type: model.ConfigXtream, Credentials: creds}
}

func TestFetchXtream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("action") {
		case "":
			fmt.Fprint(w, `{"user_info":{"auth":1,"status":"Active","exp_date":1000000000}}`)
		case "get_live_categories":
			fmt.Fprint(w, `[{"category_id":"1","category_name":"News"}]`)
		case "get_live_streams":
			fmt.Fprint(w, `[{"stream_id":7,"name":"Seven","category_id":"1","stream_icon":"http://logo/7.png"}]`)
		default:
			t.Errorf("unexpected action %q", r.URL.Query().Get("action"))
		}
	}))
	defer srv.Close()

	cfg := xtreamConfig(t, "x-1", srv.URL)
	fixed := time.Date(2026, 3, 9, 12, 0, 0, 0, time.UTC)
	loader := testLoader(srv.Client())
	loader.Now = func() time.Time { return fixed }
	res, err := loader.Fetch(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Channels) != 1 || res.Channels[0].Name != "Seven" || res.Channels[0].Category != "News" ||
		res.Channels[0].StreamURL != srv.URL+"/live/user/pass/7.m3u8" || res.Channels[0].ConfigID != "x-1" {
		t.Fatalf("unexpected channels: %+v", res.Channels)
	}
	if res.LastRefreshed != model.FormatTimestamp(fixed) {
		t.Fatalf("LastRefreshed = %q", res.LastRefreshed)
	}
	if res.AccountStatus != "Expired" {
		t.Fatalf("AccountStatus = %q, want Expired", res.AccountStatus)
	}
	wantExp := model.FormatTimestamp(time.Unix(1000000000, 0))
	if res.ExpirationDate != wantExp {
		t.Fatalf("ExpirationDate = %q, want %q", res.ExpirationDate, wantExp)
	}
}

func TestFetchXtreamActiveStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("action") {
		case "":
			future := time.Now().Add(48 * time.Hour).Unix()
			fmt.Fprintf(w, `{"user_info":{"auth":1,"status":"Active","exp_date":"%d"}}`, future)
		case "get_live_categories":
			fmt.Fprint(w, `[]`)
		case "get_live_streams":
			fmt.Fprint(w, `[]`)
		}
	}))
	defer srv.Close()
	cfg := xtreamConfig(t, "x-2", srv.URL)
	res, err := testLoader(srv.Client()).Fetch(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.AccountStatus != "Active" {
		t.Fatalf("AccountStatus = %q, want Active", res.AccountStatus)
	}
	if res.ExpirationDate == "" {
		t.Fatal("ExpirationDate should be set")
	}
}

func TestFetchXtreamAuthFailure(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		fmt.Fprint(w, `{"user_info":{"auth":0}}`)
	}))
	defer srv.Close()
	cfg := xtreamConfig(t, "x-3", srv.URL)
	_, err := testLoader(srv.Client()).Fetch(context.Background(), cfg)
	if err == nil || err.Error() != "Authentication failed" {
		t.Fatalf("err = %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
}

func TestFetchUnsupportedType(t *testing.T) {
	cfg := model.Configuration{ID: "u", Name: "U", Type: "unknown", Credentials: `{}`}
	if _, err := NewLoader().Fetch(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "Unsupported playlist type") {
		t.Fatalf("err = %v", err)
	}
}

func TestFetchCancelledContextDuringRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	loader := testLoader(srv.Client())
	loader.RetryDelay = time.Hour
	cfg := networkConfig(t, "cfg", srv.URL)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	_, err := loader.Fetch(ctx, cfg)
	if err == nil || err.Error() != "Failed to connect to server" {
		t.Fatalf("err = %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("cancelled fetch took %v", time.Since(start))
	}
}
