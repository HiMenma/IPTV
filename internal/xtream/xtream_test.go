package xtream

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"iptvplayer/internal/idutil"
)

func testClient(hc *http.Client) *Client {
	c := NewClient(hc)
	c.MaxRetries = 2
	c.RetryDelay = time.Millisecond
	return c
}

func TestEndpointFormatAndEscaping(t *testing.T) {
	got := Endpoint(Credentials{ServerURL: "http://host/", Username: "user name", Password: "p&ss"}, "get_live_categories")
	const prefix = "http://host//player_api.php?"
	if !strings.HasPrefix(got, prefix) {
		t.Fatalf("Endpoint prefix = %q", got)
	}
	vals, err := url.ParseQuery(strings.TrimPrefix(got, prefix))
	if err != nil {
		t.Fatalf("query not properly escaped: %v (%q)", err, got)
	}
	if vals.Get("username") != "user name" || vals.Get("password") != "p&ss" || vals.Get("action") != "get_live_categories" {
		t.Fatalf("query values = %v", vals)
	}
	if strings.Contains(got, "p&ss") {
		t.Fatalf("raw password leaked into query: %q", got)
	}
}

func TestGetAccountSuccess(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if r.URL.Path != "/player_api.php" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("username") != "user" || r.URL.Query().Get("password") != "pass" {
			t.Errorf("bad credentials query: %s", r.URL.RawQuery)
		}
		if r.URL.Query().Get("action") != "" {
			t.Errorf("account request should have no action, got %q", r.URL.Query().Get("action"))
		}
		fmt.Fprint(w, `{"user_info":{"auth":1,"status":"Active","exp_date":"1700000000","max_connections":"2","active_cons":"1"}}`)
	}))
	defer srv.Close()

	info, err := testClient(srv.Client()).GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "user", Password: "pass"})
	if err != nil {
		t.Fatal(err)
	}
	if !info.Auth || info.Status != "Active" || info.MaxConnections != "2" || info.ActiveConnections != "1" {
		t.Fatalf("unexpected account info: %+v", info)
	}
	if info.Expiration.Unix() != 1700000000 {
		t.Fatalf("expiration = %v", info.Expiration)
	}
	if atomic.LoadInt32(&requests) != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
}

func TestGetAccountNumericExpirationAndStringAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"user_info":{"auth":"1","status":"active","exp_date":1700000000}}`)
	}))
	defer srv.Close()
	info, err := testClient(srv.Client()).GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if !info.Auth || info.Expiration.Unix() != 1700000000 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestGetAccountAuthenticationFailedNotRetried(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		fmt.Fprint(w, `{"user_info":{"auth":0,"status":"Disabled"}}`)
	}))
	defer srv.Close()
	_, err := testClient(srv.Client()).GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"})
	if err == nil || err.Error() != "Authentication failed" {
		t.Fatalf("err = %v, want Authentication failed", err)
	}
	var xe *Error
	if !IsRetryable(err) {
	} else {
		t.Fatalf("auth failure should not be retryable: %+v", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
	_ = xe
}

func TestGetAccountMissingUserInfoIsAuthFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	_, err := testClient(srv.Client()).GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"})
	if err == nil || err.Error() != "Authentication failed" {
		t.Fatalf("err = %v", err)
	}
}

func TestGetAccountInvalidJSONNotRetried(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		fmt.Fprint(w, `not json`)
	}))
	defer srv.Close()
	_, err := testClient(srv.Client()).GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"})
	if err == nil || err.Error() != "Invalid server response" {
		t.Fatalf("err = %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
}

func TestGetAccountRetriesServerError(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, `{"user_info":{"auth":1,"status":"Active"}}`)
	}))
	defer srv.Close()
	info, err := testClient(srv.Client()).GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if !info.Auth || requests != 2 {
		t.Fatalf("info=%+v requests=%d", info, requests)
	}
}

func TestGetAccountServerErrorExhaustsRetries(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	_, err := testClient(srv.Client()).GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"})
	if err == nil || err.Error() != "Server Error" {
		t.Fatalf("err = %v", err)
	}
	if requests != 3 { // first attempt + two retries
		t.Fatalf("requests = %d, want 3", requests)
	}
}

func TestGetAccountUnauthorizedNotRetried(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	_, err := testClient(srv.Client()).GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"})
	if err == nil || err.Error() != "Unauthorized" {
		t.Fatalf("err = %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
}

func TestGetChannelsMapsFieldsAndURLs(t *testing.T) {
	var actions []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.URL.Query().Get("action")
		actions = append(actions, action)
		switch action {
		case "get_live_categories":
			fmt.Fprint(w, `[{"category_id":"1","category_name":"News"},{"category_id":2,"category_name":"Sports"}]`)
		case "get_live_streams":
			fmt.Fprint(w, `[
				{"stream_id":101,"name":"News One","stream_icon":"http://logo/1.png","category_id":"1"},
				{"stream_id":"102","name":"","logo":"http://logo/2.png","category_id":"2"},
				{"stream_id":103,"name":"No Cat","stream_icon":"http://logo/3.png","category_id":9},
				{"stream_id":104,"name":"Fallback","stream_icon":"","logo":"http://fallback.png","category_id":"1"},
				{"name":"Missing ID"},
				"not an object"
			]`)
		default:
			t.Errorf("unexpected action %q", action)
		}
	}))
	defer srv.Close()

	creds := Credentials{ServerURL: srv.URL, Username: "u", Password: "p"}
	channels, err := testClient(srv.Client()).GetChannels(context.Background(), creds, "cfg-9")
	if err != nil {
		t.Fatal(err)
	}
	if len(channels) != 4 {
		t.Fatalf("got %d channels, want 4: %+v", len(channels), channels)
	}
	if len(actions) != 2 || actions[0] != "get_live_categories" || actions[1] != "get_live_streams" {
		t.Fatalf("actions = %v", actions)
	}
	c0 := channels[0]
	wantID := idutil.NewV5(idutil.NamespaceDNS, "cfg-9:101")
	if c0.ID != wantID || c0.Name != "News One" || c0.Category != "News" || c0.LogoURL != "http://logo/1.png" ||
		c0.StreamURL != srv.URL+"/live/u/p/101.m3u8" || c0.ConfigID != "cfg-9" {
		t.Fatalf("unexpected channel 0: %+v", c0)
	}
	c1 := channels[1]
	if c1.Name != "Unknown Channel" || c1.LogoURL != "http://logo/2.png" || c1.Category != "Sports" || c1.StreamURL != srv.URL+"/live/u/p/102.m3u8" {
		t.Fatalf("unexpected channel 1: %+v", c1)
	}
	c2 := channels[2]
	if c2.Category != "" || c2.StreamURL != srv.URL+"/live/u/p/103.m3u8" {
		t.Fatalf("unexpected channel 2: %+v", c2)
	}
	c3 := channels[3]
	if c3.LogoURL != "http://fallback.png" || c3.Name != "Fallback" {
		t.Fatalf("unexpected channel 3: %+v", c3)
	}
}

func TestGetChannelsNonArrayFailsWithoutRetry(t *testing.T) {
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		switch r.URL.Query().Get("action") {
		case "get_live_categories":
			fmt.Fprint(w, `[]`)
		default:
			fmt.Fprint(w, `{"error":"nope"}`)
		}
	}))
	defer srv.Close()
	_, err := testClient(srv.Client()).GetChannels(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"}, "cfg")
	if err == nil || err.Error() != "Failed to fetch channels" {
		t.Fatalf("err = %v", err)
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2 (no retries)", requests)
	}
}

func TestGetChannelsEmptyArrays(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[]`)
	}))
	defer srv.Close()
	channels, err := testClient(srv.Client()).GetChannels(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"}, "cfg")
	if err != nil {
		t.Fatal(err)
	}
	if channels == nil || len(channels) != 0 {
		t.Fatalf("channels = %#v, want empty non-nil slice", channels)
	}
}

func TestTransportTimeoutMapping(t *testing.T) {
	// A server that accepts the connection and sleeps longer than the client
	// timeout exercises the timeout classification path.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(200 * time.Millisecond):
		}
	}))
	defer srv.Close()
	c := testClient(srv.Client())
	c.HTTP.Timeout = 20 * time.Millisecond
	c.MaxRetries = 1
	_, err := c.GetAccount(context.Background(), Credentials{ServerURL: srv.URL, Username: "u", Password: "p"})
	if err == nil || !strings.Contains(err.Error(), "Connection timeout") {
		t.Fatalf("err = %v, want Connection timeout", err)
	}
}
