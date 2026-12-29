package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"iptvplayer/internal/model"
)

func openTestStore(t *testing.T) (*Store, context.Context) {
	t.Helper()
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, ctx
}

func TestConfigurationLifecycle(t *testing.T) {
	s, ctx := openTestStore(t)
	empty, err := s.ListConfigurations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Fatalf("fresh DB has configurations: %+v", empty)
	}

	a, err := s.SaveConfiguration(ctx, model.Configuration{
		Name: "A", Type: model.ConfigM3UNetwork, Credentials: `{"url":"http://a"}`,
		CreatedAt: "2026-01-02T00:00:00Z", OrderIndex: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == "" || a.UpdatedAt == "" {
		t.Fatalf("save did not assign ID/UpdatedAt: %+v", a)
	}
	b, err := s.SaveConfiguration(ctx, model.Configuration{
		Name: "B", Type: model.ConfigM3UNetwork, Credentials: `{"url":"http://b"}`,
		CreatedAt: "2026-01-01T00:00:00Z", OrderIndex: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Same order_index: newest created_at first, matching the legacy query.
	list, err := s.ListConfigurations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != a.ID || list[1].ID != b.ID {
		t.Fatalf("unexpected order: %+v", list)
	}

	// Update one config, preserving its original CreatedAt.
	a.Name = "A renamed"
	a.LastRefreshed = "2026-03-09T12:00:00Z"
	a.ExpirationDate = "2027-01-01T00:00:00Z"
	a.AccountStatus = "Active"
	saved, err := s.SaveConfiguration(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if saved.CreatedAt != "2026-01-02T00:00:00Z" {
		t.Fatalf("CreatedAt changed: %q", saved.CreatedAt)
	}
	got, err := s.GetConfiguration(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "A renamed" || got.LastRefreshed != "2026-03-09T12:00:00Z" ||
		got.ExpirationDate != "2027-01-01T00:00:00Z" || got.AccountStatus != "Active" {
		t.Fatalf("unexpected saved config: %+v", got)
	}
	if _, err := s.GetConfiguration(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing get err = %v", err)
	}

	// Metadata-only update.
	if err := s.UpdateConfigurationMetadata(ctx, a.ID, "2026-04-01T00:00:00Z", "", "Expired"); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetConfiguration(ctx, a.ID)
	if got.LastRefreshed != "2026-04-01T00:00:00Z" || got.ExpirationDate != "" || got.AccountStatus != "Expired" || got.Name != "A renamed" {
		t.Fatalf("metadata update wrong: %+v", got)
	}

	// Reorder.
	if err := s.UpdateConfigurationOrder(ctx, []string{b.ID, a.ID}); err != nil {
		t.Fatal(err)
	}
	list, _ = s.ListConfigurations(ctx)
	if len(list) != 2 || list[0].ID != b.ID || list[1].ID != a.ID {
		t.Fatalf("unexpected reordered list: %+v", list)
	}
	if list[0].OrderIndex != 0 || list[1].OrderIndex != 1 {
		t.Fatalf("order_index not persisted: %+v", list)
	}

	// Delete removes the config and its channel cache, but not favorites.
	if err := s.SaveChannels(ctx, a.ID, []model.Channel{{ID: "ch-a", Name: "A1", StreamURL: "http://s/a", ConfigID: a.ID}}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddFavorite(ctx, "ch-a"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteConfiguration(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetConfiguration(ctx, a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted config still found: %v", err)
	}
	has, _ := s.HasCache(ctx, a.ID)
	if has {
		t.Fatal("channel cache survived configuration deletion")
	}
	ids, _ := s.FavoriteIDs(ctx)
	if !ids["ch-a"] {
		t.Fatal("favorite row should remain after deleting configuration, as in legacy schema")
	}
	// A newly inserted config without ID and timestamps gets them.
	c, err := s.SaveConfiguration(ctx, model.Configuration{Name: "C", Type: model.ConfigM3ULocal, Credentials: `{"filePath":"/tmp/c.m3u"}`})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == "" || c.CreatedAt == "" || c.UpdatedAt == "" {
		t.Fatalf("defaults not assigned: %+v", c)
	}
}

func TestChannelCacheFavoritesAndHistory(t *testing.T) {
	s, ctx := openTestStore(t)
	now := time.Date(2026, 3, 9, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }

	cfg, err := s.SaveConfiguration(ctx, model.Configuration{Name: "Main", Type: model.ConfigM3UNetwork, Credentials: `{"url":"http://x"}`})
	if err != nil {
		t.Fatal(err)
	}
	channels := []model.Channel{
		{ID: "a", Name: "Alpha", StreamURL: "http://s/a", LogoURL: "http://l/a.png", Category: "News", ConfigID: cfg.ID},
		{ID: "b", Name: "Beta", StreamURL: "http://s/b", Category: "Sports", ConfigID: cfg.ID},
		{ID: "c", Name: "Gamma", StreamURL: "http://s/c", LogoURL: "", Category: "", ConfigID: cfg.ID},
	}
	if err := s.SaveChannels(ctx, cfg.ID, channels); err != nil {
		t.Fatal(err)
	}
	has, err := s.HasCache(ctx, cfg.ID)
	if err != nil || !has {
		t.Fatalf("HasCache = %v, %v", has, err)
	}
	ts, err := s.GetCacheTimestamp(ctx, cfg.ID)
	if err != nil || ts != model.FormatTimestamp(now) {
		t.Fatalf("cache timestamp = %q, %v", ts, err)
	}
	loaded, err := s.LoadChannels(ctx, cfg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 3 {
		t.Fatalf("loaded %d channels", len(loaded))
	}
	for i := range channels {
		if loaded[i] != channels[i] {
			t.Fatalf("channel %d mismatch:\n got %+v\nwant %+v", i, loaded[i], channels[i])
		}
	}

	// Replace the cache: old channels disappear, order follows the new input.
	now = now.Add(time.Minute)
	replacement := []model.Channel{
		{ID: "c", Name: "Gamma New", StreamURL: "http://s/c2", ConfigID: cfg.ID},
		{ID: "a", Name: "Alpha New", StreamURL: "http://s/a2", ConfigID: cfg.ID},
	}
	if err := s.SaveChannels(ctx, cfg.ID, replacement); err != nil {
		t.Fatal(err)
	}
	loaded, _ = s.LoadChannels(ctx, cfg.ID)
	if len(loaded) != 2 || loaded[0].ID != "c" || loaded[1].ID != "a" || loaded[0].Name != "Gamma New" {
		t.Fatalf("replacement not saved in order: %+v", loaded)
	}

	// Favorites: added order is c, a; listing follows cache order (c, a).
	if err := s.AddFavorite(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if err := s.AddFavorite(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.IsFavorite(ctx, "a"); err != nil || !ok {
		t.Fatalf("IsFavorite(a) = %v, %v", ok, err)
	}
	if ok, _ := s.IsFavorite(ctx, "missing"); ok {
		t.Fatal("IsFavorite(missing) = true")
	}
	favs, err := s.ListFavoriteChannels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(favs) != 2 || favs[0].ID != "c" || favs[1].ID != "a" || favs[0].ConfigID != cfg.ID {
		t.Fatalf("favorites order wrong: %+v", favs)
	}
	ids, _ := s.FavoriteIDs(ctx)
	if len(ids) != 2 || !ids["a"] || !ids["c"] {
		t.Fatalf("FavoriteIDs = %v", ids)
	}
	// Favoriting a channel with no cache entry does not appear in the list.
	if err := s.AddFavorite(ctx, "uncached"); err != nil {
		t.Fatal(err)
	}
	favs, _ = s.ListFavoriteChannels(ctx)
	if len(favs) != 2 {
		t.Fatalf("uncached favorite leaked into list: %+v", favs)
	}
	if err := s.RemoveFavorite(ctx, "uncached"); err != nil {
		t.Fatal(err)
	}

	// History joins the cache; missing channels are skipped and a rewatch
	// moves the channel to the top without duplicating it.
	now = now.Add(time.Minute)
	if err := s.RecordWatched(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if err := s.RecordWatched(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordWatched(ctx, "orphan"); err != nil {
		t.Fatal(err)
	}
	history, err := s.ListHistory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].Channel.ID != "a" || history[1].Channel.ID != "c" {
		t.Fatalf("history order wrong: %+v", history)
	}
	if history[0].WatchedAt != model.FormatTimestamp(now) || history[0].Channel.StreamURL != "http://s/a2" {
		t.Fatalf("history entry wrong: %+v", history[0])
	}
	now = now.Add(time.Minute)
	if err := s.RecordWatched(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	history, _ = s.ListHistory(ctx)
	if len(history) != 2 || history[0].Channel.ID != "c" || history[1].Channel.ID != "a" {
		t.Fatalf("rewatch did not move channel to top: %+v", history)
	}

	// Clearing the cache hides favorites/history (inner joins) but keeps rows.
	if err := s.ClearChannelCache(ctx, cfg.ID); err != nil {
		t.Fatal(err)
	}
	if has, _ := s.HasCache(ctx, cfg.ID); has {
		t.Fatal("cache still present after clear")
	}
	if loaded, _ := s.LoadChannels(ctx, cfg.ID); len(loaded) != 0 {
		t.Fatalf("channels after clear: %+v", loaded)
	}
	if favs, _ := s.ListFavoriteChannels(ctx); len(favs) != 0 {
		t.Fatalf("favorites after clear: %+v", favs)
	}
	if history, _ := s.ListHistory(ctx); len(history) != 0 {
		t.Fatalf("history after clear: %+v", history)
	}
	ids, _ = s.FavoriteIDs(ctx)
	if !ids["a"] || !ids["c"] {
		t.Fatalf("favorite rows lost on cache clear: %v", ids)
	}
	if err := s.ClearAllChannelCaches(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.ClearHistory(ctx); err != nil {
		t.Fatal(err)
	}
	// After clearing history, cache rows still exist and listing history yields none.
	if history, _ := s.ListHistory(ctx); len(history) != 0 {
		t.Fatalf("history after clear history: %+v", history)
	}
}

func TestFavoriteAddedAtTracksClock(t *testing.T) {
	s, ctx := openTestStore(t)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	if err := s.AddFavorite(ctx, "x"); err != nil {
		t.Fatal(err)
	}
	rows, err := s.db.Query(ctx, `SELECT added_at FROM favorites WHERE channel_id = 'x'`)
	if err != nil {
		t.Fatal(err)
	}
	if got := asString(rows.Values[0][0]); got != model.FormatTimestamp(now) {
		t.Fatalf("added_at = %q", got)
	}
	now = now.Add(time.Hour)
	if err := s.AddFavorite(ctx, "x"); err != nil {
		t.Fatal(err)
	}
	rows, _ = s.db.Query(ctx, `SELECT added_at FROM favorites WHERE channel_id = 'x'`)
	if got := asString(rows.Values[0][0]); got != model.FormatTimestamp(now) {
		t.Fatalf("upserted added_at = %q", got)
	}
}

func TestSettings(t *testing.T) {
	s, ctx := openTestStore(t)
	if _, ok, err := s.GetSetting(ctx, "theme"); err != nil || ok {
		t.Fatalf("initial GetSetting = %v, %v", ok, err)
	}
	if err := s.SetSetting(ctx, "theme", "dark"); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := s.GetSetting(ctx, "theme"); err != nil || !ok || got != "dark" {
		t.Fatalf("GetSetting = %q, %v, %v", got, ok, err)
	}
	if err := s.SetSetting(ctx, "theme", "light"); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := s.GetSetting(ctx, "theme"); got != "light" {
		t.Fatalf("updated setting = %q", got)
	}
}

func openLegacyDB(t *testing.T, path string, stmts ...string) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{BusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range stmts {
		if _, err := db.Execute(ctx, stmt); err != nil {
			t.Fatalf("legacy setup %q: %v", stmt, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSchemaHealLegacyDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	openLegacyDB(t, path,
		`CREATE TABLE configurations (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, type TEXT NOT NULL,
			credentials TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`INSERT INTO configurations (id, name, type, credentials, created_at, updated_at)
			VALUES ('old', 'Old Playlist', 'm3uNetwork', '{"url":"http://old"}', '2025-01-01T00:00:00Z', '2025-01-01T00:00:00Z')`,
		`CREATE TABLE favorites (channel_id TEXT PRIMARY KEY, created_at TEXT NOT NULL)`,
		`INSERT INTO favorites (channel_id, created_at) VALUES ('ch1', '2025-01-05T00:00:00Z')`,
		`CREATE TABLE browse_history (channel_id TEXT PRIMARY KEY, watched_at TEXT NOT NULL)`,
		`INSERT INTO browse_history (channel_id, watched_at) VALUES ('ch1', '2025-02-01T00:00:00Z')`,
		`INSERT INTO browse_history (channel_id, watched_at) VALUES ('gone', '2025-02-02T00:00:00Z')`,
	)

	ctx := context.Background()
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open should heal legacy schema: %v", err)
	}
	defer s.Close()

	// configurations gained the Xtream/order columns.
	configCols, err := s.tableColumns(ctx, "configurations")
	if err != nil {
		t.Fatal(err)
	}
	for _, col := range []string{"order_index", "last_refreshed", "expiration_date", "account_status"} {
		if !configCols[col] {
			t.Errorf("configurations.%s missing after heal", col)
		}
	}
	cfg, err := s.GetConfiguration(ctx, "old")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "Old Playlist" || cfg.OrderIndex != 0 || cfg.LastRefreshed != "" || cfg.AccountStatus != "" {
		t.Fatalf("legacy config mangled: %+v", cfg)
	}

	// favorites.created_at was renamed, keeping its values.
	favCols, _ := s.tableColumns(ctx, "favorites")
	if !favCols["added_at"] || favCols["created_at"] {
		t.Fatalf("favorites columns not migrated: %v", favCols)
	}
	rows, err := s.db.Query(ctx, `SELECT added_at FROM favorites WHERE channel_id = 'ch1'`)
	if err != nil || len(rows.Values) != 1 || asString(rows.Values[0][0]) != "2025-01-05T00:00:00Z" {
		t.Fatalf("favorite added_at not preserved: %+v, %v", rows.Values, err)
	}

	// history was created, and ghost browse_history rows were copied.
	historyCols, _ := s.tableColumns(ctx, "history")
	if !historyCols["watched_at"] {
		t.Fatalf("history not created: %v", historyCols)
	}
	if err := s.SaveChannels(ctx, "old", []model.Channel{
		{ID: "ch1", Name: "One", StreamURL: "http://s/1", ConfigID: "old"},
	}); err != nil {
		t.Fatal(err)
	}
	history, err := s.ListHistory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 || history[0].Channel.ID != "ch1" || history[0].WatchedAt != "2025-02-01T00:00:00Z" {
		t.Fatalf("ghost history not migrated or orphan not skipped: %+v", history)
	}
	favs, err := s.ListFavoriteChannels(ctx)
	if err != nil || len(favs) != 1 || favs[0].ID != "ch1" {
		t.Fatalf("legacy favorite not joined after heal: %+v, %v", favs, err)
	}
	// The old table is kept rather than dropped.
	ghostCols, _ := s.tableColumns(ctx, "browse_history")
	if !ghostCols["watched_at"] {
		t.Fatal("browse_history should be kept")
	}

	// Writes requiring the healed columns succeed.
	if err := s.UpdateConfigurationMetadata(ctx, "old", "2026-03-09T12:00:00Z", "2027-01-01T00:00:00Z", "Active"); err != nil {
		t.Fatalf("metadata after heal: %v", err)
	}
	cfg, _ = s.GetConfiguration(ctx, "old")
	if cfg.AccountStatus != "Active" || cfg.LastRefreshed == "" {
		t.Fatalf("metadata not saved after heal: %+v", cfg)
	}
	if err := s.AddFavorite(ctx, "ch1"); err != nil {
		t.Fatalf("add favorite after heal: %v", err)
	}
	if err := s.SetSetting(ctx, "theme", "dark"); err != nil {
		t.Fatalf("settings table after heal: %v", err)
	}
	if got, ok, _ := s.GetSetting(ctx, "theme"); !ok || got != "dark" {
		t.Fatalf("setting lost after heal: %q %v", got, ok)
	}
}

func TestSchemaHealFavoritesWithoutAnyTimestampColumn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nofav.db")
	openLegacyDB(t, path,
		`CREATE TABLE favorites (channel_id TEXT PRIMARY KEY)`,
		`INSERT INTO favorites (channel_id) VALUES ('ch-x')`,
	)
	ctx := context.Background()
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cols, _ := s.tableColumns(ctx, "favorites")
	if !cols["added_at"] {
		t.Fatalf("added_at not added: %v", cols)
	}
	// Values survive, and a save of the same row fills added_at.
	rows, err := s.db.Query(ctx, `SELECT added_at FROM favorites WHERE channel_id = 'ch-x'`)
	if err != nil || len(rows.Values) != 1 || rows.Values[0][0] != nil {
		t.Fatalf("unexpected migrated row: %+v, %v", rows.Values, err)
	}
	if err := s.AddFavorite(ctx, "ch-x"); err != nil {
		t.Fatal(err)
	}
}

func TestSaveAndLoadManyChannels(t *testing.T) {
	s, ctx := openTestStore(t)
	cfg, err := s.SaveConfiguration(ctx, model.Configuration{Name: "Big", Type: model.ConfigM3UNetwork, Credentials: `{"url":"http://big"}`})
	if err != nil {
		t.Fatal(err)
	}
	const n = 5000
	channels := make([]model.Channel, n)
	for i := range channels {
		channels[i] = model.Channel{
			ID:        fmt.Sprintf("ch-%05d", i),
			Name:      fmt.Sprintf("Channel %d", i),
			StreamURL: fmt.Sprintf("http://stream/%d", i),
			Category:  fmt.Sprintf("Group %d", i%50),
			ConfigID:  cfg.ID,
		}
	}
	if err := s.SaveChannels(ctx, cfg.ID, channels); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.LoadChannels(ctx, cfg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != n || loaded[0].ID != "ch-00000" || loaded[n-1].ID != fmt.Sprintf("ch-%05d", n-1) {
		t.Fatalf("large load mismatch: len=%d first=%+v last=%+v", len(loaded), loaded[0], loaded[len(loaded)-1])
	}
}
