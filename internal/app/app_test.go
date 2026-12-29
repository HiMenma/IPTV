package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"iptvplayer/internal/model"
	"iptvplayer/internal/player"
	"iptvplayer/internal/relay"
	"iptvplayer/internal/store"
)

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timed out waiting for condition")
}

func hasText(tr *ui.Tester, want string) bool {
	return slices.Contains(tr.Texts(), want)
}

// TestShellSmoke builds the main view headlessly and opens the add-playlist
// dialog to catch panics in the UI wiring.
func TestShellSmoke(t *testing.T) {
	a := newApp()
	tr := ui.NewTester(a.view, 1200, 800)
	defer tr.Close()
	tr.Advance(20 * time.Millisecond)

	texts := tr.Texts()
	for _, want := range []string{"Playlists", "Favorites", "History", "My Playlists", "No playlists yet"} {
		if !slices.Contains(texts, want) {
			t.Fatalf("expected %q in initial view, got %v", want, texts)
		}
	}

	if err := tr.Click("Add playlist"); err != nil {
		t.Fatalf("click Add playlist: %v", err)
	}
	if !a.formOpen.Peek() {
		t.Fatal("add playlist dialog did not open")
	}
	texts = tr.Texts()
	for _, want := range []string{"Name", "Type", "URL", "Cancel", "Save"} {
		if !slices.Contains(texts, want) {
			t.Fatalf("expected %q in form dialog, got %v", want, texts)
		}
	}
}

// TestChannelBrowserSmoke wires a real SQLite store with cached channels and
// drives the view headlessly through filtering, tab switching and navigation.
func TestChannelBrowserSmoke(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "iptv_test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	cfg, err := st.SaveConfiguration(ctx, model.Configuration{
		Name:        "Test playlist",
		Type:        model.ConfigM3UNetwork,
		Credentials: `{"url":"http://example.com/list.m3u"}`,
	})
	if err != nil {
		t.Fatalf("save configuration: %v", err)
	}
	channels := []model.Channel{
		{ID: "c1", Name: "Alpha News", StreamURL: "http://example.com/1.m3u8", Category: "News", ConfigID: cfg.ID},
		{ID: "c2", Name: "Beta Sports", StreamURL: "http://example.com/2.m3u8", Category: "Sports", ConfigID: cfg.ID},
		{ID: "c3", Name: "Gamma News", StreamURL: "http://example.com/3.m3u8", Category: "News", ConfigID: cfg.ID},
	}
	if err := st.SaveChannels(ctx, cfg.ID, channels); err != nil {
		t.Fatalf("save channels: %v", err)
	}
	if err := st.AddFavorite(ctx, "c1"); err != nil {
		t.Fatalf("add favorite: %v", err)
	}

	a := newApp()
	a.store = st
	a.dbCtx = ctx
	a.cancel = cancel
	configs, err := st.ListConfigurations(ctx)
	if err != nil {
		t.Fatalf("list configurations: %v", err)
	}
	a.configs.Set(configs)
	favs, err := st.ListFavoriteChannels(ctx)
	if err != nil {
		t.Fatalf("list favorite channels: %v", err)
	}
	a.favorites.Set(favs)
	ids, err := st.FavoriteIDs(ctx)
	if err != nil {
		t.Fatalf("favorite ids: %v", err)
	}
	syncFavSet(a.favSet, ids)

	tr := ui.NewTester(a.view, 1200, 800)
	defer tr.Close()
	tr.Advance(20 * time.Millisecond)

	waitFor(t, func() bool {
		tr.Advance(10 * time.Millisecond)
		return !a.loading.Peek() && len(a.filtered.Peek()) == 3
	})
	tr.Advance(20 * time.Millisecond)
	for _, want := range []string{"Alpha News", "Beta Sports", "Gamma News"} {
		if !hasText(tr, want) {
			t.Fatalf("expected channel %q on screen, got %v", want, tr.Texts())
		}
	}

	// Search filters the bound list.
	a.query.Set("beta")
	waitFor(t, func() bool {
		tr.Advance(10 * time.Millisecond)
		return len(a.filtered.Peek()) == 1
	})
	tr.Advance(20 * time.Millisecond)
	if !hasText(tr, "Beta Sports") || hasText(tr, "Alpha News") {
		t.Fatalf("search filter not reflected in view: %v", tr.Texts())
	}
	a.query.Set("")
	waitFor(t, func() bool {
		tr.Advance(10 * time.Millisecond)
		return len(a.filtered.Peek()) == 3
	})

	// Back to the playlist manager and select the playlist again by clicking
	// its row, which exercises the bound selected-playlist switch.
	if err := tr.Click("All playlists"); err != nil {
		t.Fatalf("click All playlists: %v", err)
	}
	tr.Advance(20 * time.Millisecond)
	if a.selectedConfigID.Peek() != "" {
		t.Fatal("expected Playlists button to clear the selection")
	}
	if !hasText(tr, "More options") || !hasText(tr, "Test playlist") {
		t.Fatalf("playlist manager not shown: %v", tr.Texts())
	}
	if err := tr.Click("Test playlist"); err != nil {
		t.Fatalf("click playlist row: %v", err)
	}
	waitFor(t, func() bool {
		tr.Advance(10 * time.Millisecond)
		return a.selectedConfigID.Peek() == cfg.ID && !a.loading.Peek() && len(a.filtered.Peek()) == 3
	})
	tr.Advance(20 * time.Millisecond)
	if !hasText(tr, "Alpha News") {
		t.Fatalf("channel panel did not reopen: %v", tr.Texts())
	}

	// The star button toggles a favorite without activating (playing) the
	// row, and the favorites list updates without a manual refresh.
	if err := tr.Click("Favorite Beta Sports"); err != nil {
		t.Fatalf("click favorite button: %v", err)
	}
	waitFor(t, func() bool {
		tr.Advance(10 * time.Millisecond)
		ok, err := st.IsFavorite(ctx, "c2")
		return err == nil && ok && len(a.favorites.Peek()) == 2
	})
	if a.page.Peek() != pageHome {
		t.Fatal("favorite button click should not start playback")
	}

	// Favorites tab lists only the starred channels.
	if err := tr.Click("Favorites"); err != nil {
		t.Fatalf("click Favorites: %v", err)
	}
	tr.Advance(20 * time.Millisecond)
	if !hasText(tr, "Alpha News") || !hasText(tr, "Beta Sports") || hasText(tr, "Gamma News") {
		t.Fatalf("favorites tab wrong: %v", tr.Texts())
	}

	// History tab starts empty.
	if err := tr.Click("History"); err != nil {
		t.Fatalf("click History: %v", err)
	}
	tr.Advance(20 * time.Millisecond)
	if !hasText(tr, "No history yet") {
		t.Fatalf("history empty state missing: %v", tr.Texts())
	}
}

// TestAddPlaylistSmoke fills the add-playlist form, saves, fetches a remote
// M3U from a test server in the background and shows the loaded channels.
func TestAddPlaylistSmoke(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const playlist = "#EXTM3U\n" +
		"#EXTINF:-1 group-title=\"News\",Remote One\nhttp://example.com/stream/1.m3u8\n" +
		"#EXTINF:-1 group-title=\"Sports\",Remote Two\nhttp://example.com/stream/2.m3u8\n" +
		"#EXTINF:-1 group-title=\"News\",Remote Three\nhttp://example.com/stream/3.m3u8\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/x-mpegurl")
		_, _ = w.Write([]byte(playlist))
	}))
	defer srv.Close()

	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "iptv_add_test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	a := newApp()
	a.store = st
	a.dbCtx = ctx
	a.cancel = cancel

	tr := ui.NewTester(a.view, 1200, 800)
	defer tr.Close()
	tr.Advance(20 * time.Millisecond)

	if err := tr.Click("Add playlist"); err != nil {
		t.Fatalf("click Add playlist: %v", err)
	}
	// Saving with an empty name shows the inline validation error.
	a.formURL.Set(srv.URL + "/list.m3u")
	if err := tr.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	tr.Advance(20 * time.Millisecond)
	if a.formError.Peek() != "Configuration name cannot be empty" {
		t.Fatalf("expected name validation error, got %q", a.formError.Peek())
	}
	if !hasText(tr, "Configuration name cannot be empty") {
		t.Fatalf("validation error not shown: %v", tr.Texts())
	}

	a.formName.Set("Remote")
	if err := tr.Click("Save"); err != nil {
		t.Fatalf("click Save again: %v", err)
	}
	waitFor(t, func() bool {
		tr.Advance(10 * time.Millisecond)
		return a.store != nil && len(a.configs.Peek()) == 1 && !a.loading.Peek() &&
			len(a.filtered.Peek()) == 3 && a.configs.Peek()[0].LastRefreshed != ""
	})
	tr.Advance(20 * time.Millisecond)
	if a.formOpen.Peek() {
		t.Fatal("form dialog should close after save")
	}
	if a.selectedConfigID.Peek() != a.configs.Peek()[0].ID {
		t.Fatal("new playlist should be selected")
	}
	for _, want := range []string{"Remote", "Remote One", "Remote Two", "Remote Three", "News", "Sports"} {
		if !hasText(tr, want) {
			t.Fatalf("expected %q on screen, got %v", want, tr.Texts())
		}
	}
	// Metadata from the loader is persisted on the configuration.
	stored, err := st.GetConfiguration(ctx, a.configs.Peek()[0].ID)
	if err != nil {
		t.Fatalf("get configuration: %v", err)
	}
	if stored.LastRefreshed == "" {
		t.Fatal("last_refreshed was not persisted")
	}
	// The channels are cached for the next launch.
	cached, err := st.LoadChannels(ctx, stored.ID)
	if err != nil || len(cached) != 3 {
		t.Fatalf("expected 3 cached channels, got %d (err=%v)", len(cached), err)
	}
}

// TestPlayerErrorOverlay checks the fatal error screen: the message is
// redacted and both Retry Playback and Back to List are available.
func TestPlayerErrorOverlay(t *testing.T) {
	a := newApp()
	tr := ui.NewTester(a.view, 1200, 800)
	defer tr.Close()
	tr.Advance(20 * time.Millisecond)

	a.nowPlaying.Set(model.Channel{Name: "Test Channel"})
	a.page.Set(pagePlayer)
	a.pState.Set(int(player.StateFatal))
	a.pMsg.Set("Failed to open http://alice:hunter2@example.com/live/alice/hunter2/1.ts?token=xyz")
	tr.Advance(20 * time.Millisecond)

	for _, want := range []string{"Playback Error", "Retry Playback", "Back to List", "← Back"} {
		if !hasText(tr, want) {
			t.Fatalf("expected %q on player error screen, got %v", want, tr.Texts())
		}
	}
	for _, secret := range []string{"hunter2", "token=xyz"} {
		for _, text := range tr.Texts() {
			if strings.Contains(text, secret) {
				t.Fatalf("error message leaked %q: %q", secret, text)
			}
		}
	}
	var shown string
	for _, text := range tr.Texts() {
		if strings.Contains(text, "Failed to open") {
			shown = text
		}
	}
	if !strings.Contains(shown, "***") {
		t.Fatalf("expected redacted URL in %q", shown)
	}

	if err := tr.Click("Back to List"); err != nil {
		t.Fatalf("click Back to List: %v", err)
	}
	tr.Advance(20 * time.Millisecond)
	if a.page.Peek() != pageHome {
		t.Fatal("Back to List did not return to the main shell")
	}
	if !hasText(tr, "No playlists yet") {
		t.Fatalf("main shell not restored: %v", tr.Texts())
	}
}

func TestValidateUserAgent(t *testing.T) {
	cases := []struct {
		in, want, msg string
	}{
		{"VLC/3.0.12 LibVLC/3.0.12", "VLC/3.0.12 LibVLC/3.0.12", ""},
		{"  MyAgent/1.0  ", "MyAgent/1.0", ""},
		{"", "", "User-Agent cannot be empty"},
		{"   ", "", "User-Agent cannot be empty"},
		{"Bad\r\nAgent", "", "User-Agent cannot contain line breaks"},
		{"Bad\tAgent", "", "User-Agent contains invalid characters"},
		{strings.Repeat("x", relay.MaxUserAgentLength+1), "", "User-Agent must be 512 characters or less"},
	}
	for _, tc := range cases {
		got, msg := validateUserAgent(tc.in)
		if got != tc.want || msg != tc.msg {
			t.Errorf("validateUserAgent(%q) = (%q, %q), want (%q, %q)", tc.in, got, msg, tc.want, tc.msg)
		}
	}
}

func TestValidateRefererAndCookie(t *testing.T) {
	refCases := []struct {
		in, want, msg string
	}{
		{"", "", ""},
		{"   ", "", ""},
		{"https://example.com/watch?v=1", "https://example.com/watch?v=1", ""},
		{"  http://example.com/  ", "http://example.com/", ""},
		{"ftp://example.com/", "", "Referer must be a valid http:// or https:// URL"},
		{"not a url", "", "Referer must be a valid http:// or https:// URL"},
		{"https://example.com/a b", "", "Referer must be a valid http:// or https:// URL"},
		{"https://example.com/\r\nX: y", "", "Referer cannot contain line breaks"},
		{"https://example.com/\tx", "", "Referer contains invalid characters"},
		{strings.Repeat("r", relay.MaxRefererLength+1), "", "Referer must be 2048 characters or less"},
	}
	for _, tc := range refCases {
		got, msg := validateReferer(tc.in)
		if got != tc.want || msg != tc.msg {
			t.Errorf("validateReferer(%q) = (%q, %q), want (%q, %q)", tc.in, got, msg, tc.want, tc.msg)
		}
	}
	cookieCases := []struct {
		in, want, msg string
	}{
		{"", "", ""},
		{"   ", "", ""},
		{"a=1; b=2", "a=1; b=2", ""},
		{"  a=1  ", "a=1", ""},
		{"a=1\r\nX: y", "", "Cookie cannot contain line breaks"},
		{"a=1\tb=2", "", "Cookie contains invalid characters"},
		{strings.Repeat("c", relay.MaxCookieLength+1), "", "Cookie must be 8192 characters or less"},
	}
	for _, tc := range cookieCases {
		got, msg := validateCookie(tc.in)
		if got != tc.want || msg != tc.msg {
			t.Errorf("validateCookie(%q) = (%q, %q), want (%q, %q)", tc.in, got, msg, tc.want, tc.msg)
		}
	}
}

func TestPlaybackHeadersDialogSmoke(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "iptv_headers_test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	srv, err := relay.New("")
	if err != nil {
		t.Fatalf("relay: %v", err)
	}
	defer srv.Close()

	a := newApp()
	a.store = st
	a.dbCtx = ctx
	a.cancel = cancel
	a.relay = srv
	tr := ui.NewTester(a.view, 1200, 800)
	defer tr.Close()
	tr.Advance(20 * time.Millisecond)

	if !hasText(tr, relay.DefaultUserAgent) {
		t.Fatalf("default User-Agent not shown in sidebar: %v", tr.Texts())
	}
	if err := tr.Click("Playback headers"); err != nil {
		t.Fatalf("click Playback headers: %v", err)
	}
	if !a.headersOpen.Peek() {
		t.Fatal("playback headers dialog did not open")
	}
	if a.uaInput.Peek() != relay.DefaultUserAgent || a.refererInput.Peek() != "" || a.cookieInput.Peek() != "" {
		t.Fatalf("dialog inputs = (%q, %q, %q)", a.uaInput.Peek(), a.refererInput.Peek(), a.cookieInput.Peek())
	}

	a.uaInput.Set("   ")
	if err := tr.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	tr.Advance(20 * time.Millisecond)
	if a.headersError.Peek() != "User-Agent cannot be empty" || !hasText(tr, "User-Agent cannot be empty") {
		t.Fatalf("empty UA validation not shown: %q / %v", a.headersError.Peek(), tr.Texts())
	}

	a.uaInput.Set("MyPlayer/1.0")
	a.refererInput.Set("ftp://example.com/")
	if err := tr.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	tr.Advance(20 * time.Millisecond)
	if a.headersError.Peek() != "Referer must be a valid http:// or https:// URL" {
		t.Fatalf("invalid Referer validation = %q", a.headersError.Peek())
	}

	a.refererInput.Set("https://ref.example/watch")
	a.cookieInput.Set("a=1\r\nb=2")
	if err := tr.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	tr.Advance(20 * time.Millisecond)
	if a.headersError.Peek() != "Cookie cannot contain line breaks" {
		t.Fatalf("invalid Cookie validation = %q", a.headersError.Peek())
	}

	a.cookieInput.Set("session=abc; theme=dark")
	if err := tr.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	waitFor(t, func() bool {
		tr.Advance(10 * time.Millisecond)
		vUA, ok1, e1 := st.GetSetting(ctx, settingUserAgent)
		vRef, ok2, e2 := st.GetSetting(ctx, settingReferer)
		vCk, ok3, e3 := st.GetSetting(ctx, settingCookie)
		relayHeaders := srv.Headers()
		return e1 == nil && e2 == nil && e3 == nil && ok1 && ok2 && ok3 &&
			vUA == "MyPlayer/1.0" && vRef == "https://ref.example/watch" && vCk == "session=abc; theme=dark" &&
			a.userAgent.Peek() == "MyPlayer/1.0" && a.referer.Peek() == "https://ref.example/watch" &&
			a.cookie.Peek() == "session=abc; theme=dark" && !a.headersOpen.Peek() &&
			relayHeaders.UserAgent == "MyPlayer/1.0" && relayHeaders.Referer == "https://ref.example/watch" &&
			relayHeaders.Cookie == "session=abc; theme=dark"
	})
	tr.Advance(20 * time.Millisecond)
	if !hasText(tr, "MyPlayer/1.0") {
		t.Fatalf("updated User-Agent not shown in sidebar: %v", tr.Texts())
	}

	// Reopening and choosing Reset to default fills defaults without saving
	// until Save is pressed.
	if err := tr.Click("Playback headers"); err != nil {
		t.Fatalf("reopen Playback headers: %v", err)
	}
	if a.uaInput.Peek() != "MyPlayer/1.0" || a.refererInput.Peek() != "https://ref.example/watch" || a.cookieInput.Peek() != "session=abc; theme=dark" {
		t.Fatalf("reopened inputs = (%q, %q, %q)", a.uaInput.Peek(), a.refererInput.Peek(), a.cookieInput.Peek())
	}
	if err := tr.Click("Reset to default"); err != nil {
		t.Fatalf("click Reset to default: %v", err)
	}
	if a.uaInput.Peek() != relay.DefaultUserAgent || a.refererInput.Peek() != "" || a.cookieInput.Peek() != "" {
		t.Fatalf("reset inputs = (%q, %q, %q)", a.uaInput.Peek(), a.refererInput.Peek(), a.cookieInput.Peek())
	}
	if a.userAgent.Peek() != "MyPlayer/1.0" || a.referer.Peek() != "https://ref.example/watch" || a.cookie.Peek() != "session=abc; theme=dark" {
		t.Fatalf("reset changed saved values prematurely: (%q, %q, %q)", a.userAgent.Peek(), a.referer.Peek(), a.cookie.Peek())
	}
}
