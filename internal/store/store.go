// Package store persists configurations, favorites, watch history, channel
// caches and settings in SQLite. Every Open scans the physical schema and
// repairs tables left by older versions before any repository call runs.
package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"iptvplayer/internal/idutil"
	"iptvplayer/internal/model"
)

// ErrNotFound is returned when a configuration does not exist.
var ErrNotFound = errors.New("not found")

// Store owns a SQLite connection. Methods are safe for concurrent use; the
// SQLite driver itself runs on the host in a native module.
type Store struct {
	mu  sync.Mutex
	db  *sqlite.DB
	now func() time.Time
}

// Open opens (or creates) the SQLite database at path and runs the startup
// schema repair. Callers must Close the store when done.
func Open(ctx context.Context, path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("store: empty database path")
	}
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{BusyTimeout: 5 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("store: open database: %w", err)
	}
	s := &Store{db: db, now: time.Now}
	if err := s.ensureSchema(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

const (
	createConfigurations = `CREATE TABLE IF NOT EXISTS configurations (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		credentials TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		order_index INTEGER DEFAULT 0,
		last_refreshed TEXT,
		expiration_date TEXT,
		account_status TEXT
	)`
	createFavorites = `CREATE TABLE IF NOT EXISTS favorites (
		channel_id TEXT PRIMARY KEY,
		added_at TEXT NOT NULL
	)`
	createHistory = `CREATE TABLE IF NOT EXISTS history (
		channel_id TEXT PRIMARY KEY,
		watched_at TEXT NOT NULL
	)`
	createChannelCache = `CREATE TABLE IF NOT EXISTS channel_cache (
		config_id TEXT NOT NULL,
		channel_id TEXT NOT NULL,
		name TEXT NOT NULL,
		stream_url TEXT NOT NULL,
		logo_url TEXT,
		category TEXT,
		cached_at TEXT NOT NULL,
		PRIMARY KEY (config_id, channel_id)
	)`
	createSettings = `CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`
	createIndexFavorites    = `CREATE INDEX IF NOT EXISTS idx_favorites_id ON favorites(channel_id)`
	createIndexHistory      = `CREATE INDEX IF NOT EXISTS idx_history_id ON history(channel_id)`
	createIndexChannelCache = `CREATE INDEX IF NOT EXISTS idx_channel_cache_id ON channel_cache(channel_id)`
)

// ensureSchema does not trust a schema version: it creates any missing table
// and inspects the physical columns of old tables, repairing the differences
// recorded in DEV_NOTES.md (missing history table, favorites.created_at
// instead of added_at, missing Xtream columns on configurations, and rows left
// in the ghost browse_history table).
func (s *Store) ensureSchema(ctx context.Context) error {
	creates := []string{
		createConfigurations,
		createFavorites,
		createHistory,
		createChannelCache,
		createSettings,
		createIndexFavorites,
		createIndexHistory,
		createIndexChannelCache,
	}
	for _, stmt := range creates {
		if _, err := s.db.Execute(ctx, stmt); err != nil {
			return fmt.Errorf("store: migrate schema: %w", err)
		}
	}

	configCols, err := s.tableColumns(ctx, "configurations")
	if err != nil {
		return err
	}
	configAdditions := []struct {
		name string
		ddl  string
	}{
		{"order_index", `ALTER TABLE configurations ADD COLUMN order_index INTEGER DEFAULT 0`},
		{"last_refreshed", `ALTER TABLE configurations ADD COLUMN last_refreshed TEXT`},
		{"expiration_date", `ALTER TABLE configurations ADD COLUMN expiration_date TEXT`},
		{"account_status", `ALTER TABLE configurations ADD COLUMN account_status TEXT`},
	}
	for _, add := range configAdditions {
		if configCols[add.name] {
			continue
		}
		if _, err := s.db.Execute(ctx, add.ddl); err != nil {
			return fmt.Errorf("store: add configurations.%s: %w", add.name, err)
		}
	}

	// favorites used to have created_at; rename it so added_at has old values,
	// and fall back to adding a nullable column if the table had neither.
	if err := s.ensureColumn(ctx, "favorites", "added_at", "created_at",
		`ALTER TABLE favorites RENAME COLUMN created_at TO added_at`,
		`ALTER TABLE favorites ADD COLUMN added_at TEXT`); err != nil {
		return err
	}
	// history may have been created incompletely by an early build.
	if err := s.ensureColumn(ctx, "history", "watched_at", "created_at",
		`ALTER TABLE history RENAME COLUMN created_at TO watched_at`,
		`ALTER TABLE history ADD COLUMN watched_at TEXT`); err != nil {
		return err
	}

	// The ghost table from DEV_NOTES.md: some installs wrote history under
	// browse_history. Copy those rows into history instead of dropping them.
	// This is best effort; a malformed legacy table must not stop startup.
	ghostCols, err := s.tableColumns(ctx, "browse_history")
	if err == nil && len(ghostCols) > 0 && ghostCols["channel_id"] {
		ts := ""
		switch {
		case ghostCols["watched_at"]:
			ts = "watched_at"
		case ghostCols["created_at"]:
			ts = "created_at"
		}
		if ts != "" {
			_, _ = s.db.Execute(ctx, `INSERT OR IGNORE INTO history (channel_id, watched_at)
				SELECT channel_id, `+ts+` FROM browse_history
				WHERE channel_id IS NOT NULL AND channel_id != ''`)
		}
	}
	return nil
}

func (s *Store) tableColumns(ctx context.Context, table string) (map[string]bool, error) {
	rows, err := s.db.Query(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return nil, fmt.Errorf("store: inspect table %s: %w", table, err)
	}
	cols := make(map[string]bool, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) > 1 {
			cols[asString(row[1])] = true
		}
	}
	return cols, nil
}

func (s *Store) ensureColumn(ctx context.Context, table, target, legacySource, renameDDL, addDDL string) error {
	cols, err := s.tableColumns(ctx, table)
	if err != nil {
		return err
	}
	if cols[target] {
		return nil
	}
	ddl := addDDL
	if legacySource != "" && cols[legacySource] {
		ddl = renameDDL
	}
	if _, err := s.db.Execute(ctx, ddl); err != nil {
		return fmt.Errorf("store: repair %s.%s: %w", table, target, err)
	}
	return nil
}

// --- configurations ---

const configurationColumns = `id, name, type, credentials, created_at, updated_at, order_index, last_refreshed, expiration_date, account_status`

// ListConfigurations returns configurations in display order.
func (s *Store) ListConfigurations(ctx context.Context) ([]model.Configuration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT `+configurationColumns+` FROM configurations
		ORDER BY order_index ASC, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("store: list configurations: %w", err)
	}
	out := make([]model.Configuration, 0, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) < 10 {
			continue
		}
		out = append(out, model.Configuration{
			ID:             asString(row[0]),
			Name:           asString(row[1]),
			Type:           model.ConfigType(asString(row[2])),
			Credentials:    asString(row[3]),
			CreatedAt:      asString(row[4]),
			UpdatedAt:      asString(row[5]),
			OrderIndex:     asInt(row[6]),
			LastRefreshed:  asString(row[7]),
			ExpirationDate: asString(row[8]),
			AccountStatus:  asString(row[9]),
		})
	}
	return out, nil
}

// GetConfiguration returns one configuration by ID, or ErrNotFound.
func (s *Store) GetConfiguration(ctx context.Context, id string) (model.Configuration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getConfigurationLocked(ctx, id)
}

func (s *Store) getConfigurationLocked(ctx context.Context, id string) (model.Configuration, error) {
	rows, err := s.db.Query(ctx, `SELECT `+configurationColumns+` FROM configurations WHERE id = ?`, id)
	if err != nil {
		return model.Configuration{}, fmt.Errorf("store: get configuration: %w", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) < 10 {
		return model.Configuration{}, ErrNotFound
	}
	row := rows.Values[0]
	return model.Configuration{
		ID:             asString(row[0]),
		Name:           asString(row[1]),
		Type:           model.ConfigType(asString(row[2])),
		Credentials:    asString(row[3]),
		CreatedAt:      asString(row[4]),
		UpdatedAt:      asString(row[5]),
		OrderIndex:     asInt(row[6]),
		LastRefreshed:  asString(row[7]),
		ExpirationDate: asString(row[8]),
		AccountStatus:  asString(row[9]),
	}, nil
}

// SaveConfiguration inserts or updates a configuration. New configurations get
// a UUIDv4 and the current time; every save refreshes updated_at.
func (s *Store) SaveConfiguration(ctx context.Context, cfg model.Configuration) (model.Configuration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := model.FormatTimestamp(s.now())
	if cfg.ID == "" {
		cfg.ID = idutil.NewV4()
	}
	if cfg.CreatedAt == "" {
		if existing, err := s.getConfigurationLocked(ctx, cfg.ID); err == nil && existing.CreatedAt != "" {
			cfg.CreatedAt = existing.CreatedAt
		} else {
			cfg.CreatedAt = now
		}
	}
	cfg.UpdatedAt = now
	_, err := s.db.Execute(ctx, `INSERT INTO configurations
		(id, name, type, credentials, created_at, updated_at, order_index, last_refreshed, expiration_date, account_status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			type = excluded.type,
			credentials = excluded.credentials,
			updated_at = excluded.updated_at,
			order_index = excluded.order_index,
			last_refreshed = excluded.last_refreshed,
			expiration_date = excluded.expiration_date,
			account_status = excluded.account_status`,
		cfg.ID, cfg.Name, string(cfg.Type), cfg.Credentials, cfg.CreatedAt, cfg.UpdatedAt,
		cfg.OrderIndex, nullable(cfg.LastRefreshed), nullable(cfg.ExpirationDate), nullable(cfg.AccountStatus))
	if err != nil {
		return model.Configuration{}, fmt.Errorf("store: save configuration: %w", err)
	}
	return cfg, nil
}

// DeleteConfiguration deletes a configuration and its cached channels. As in
// the legacy schema there are no foreign keys, so favorites and history rows
// stay; they simply stop joining to a cached channel.
func (s *Store) DeleteConfiguration(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		if _, err := tx.Execute(`DELETE FROM channel_cache WHERE config_id = ?`, id); err != nil {
			return err
		}
		_, err := tx.Execute(`DELETE FROM configurations WHERE id = ?`, id)
		return err
	})
	if err != nil {
		return fmt.Errorf("store: delete configuration: %w", err)
	}
	return nil
}

// UpdateConfigurationOrder stores the given order: ids[0] gets index 0, and
// so on.
func (s *Store) UpdateConfigurationOrder(ctx context.Context, ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		for i, id := range ids {
			if _, err := tx.Execute(`UPDATE configurations SET order_index = ? WHERE id = ?`, i, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("store: reorder configurations: %w", err)
	}
	return nil
}

// UpdateConfigurationMetadata records when a playlist was last refreshed and,
// for Xtream accounts, their status and expiration.
func (s *Store) UpdateConfigurationMetadata(ctx context.Context, id, lastRefreshed, expirationDate, accountStatus string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Execute(ctx, `UPDATE configurations SET
		last_refreshed = ?, expiration_date = ?, account_status = ?, updated_at = ?
		WHERE id = ?`,
		nullable(lastRefreshed), nullable(expirationDate), nullable(accountStatus),
		model.FormatTimestamp(s.now()), id)
	if err != nil {
		return fmt.Errorf("store: update configuration metadata: %w", err)
	}
	return nil
}

// --- favorites ---

// AddFavorite marks a channel as favorite, updating added_at if it already is.
func (s *Store) AddFavorite(ctx context.Context, channelID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Execute(ctx, `INSERT INTO favorites (channel_id, added_at) VALUES (?, ?)
		ON CONFLICT(channel_id) DO UPDATE SET added_at = excluded.added_at`,
		channelID, model.FormatTimestamp(s.now()))
	if err != nil {
		return fmt.Errorf("store: add favorite: %w", err)
	}
	return nil
}

// RemoveFavorite clears a channel's favorite mark.
func (s *Store) RemoveFavorite(ctx context.Context, channelID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Execute(ctx, `DELETE FROM favorites WHERE channel_id = ?`, channelID); err != nil {
		return fmt.Errorf("store: remove favorite: %w", err)
	}
	return nil
}

// IsFavorite reports whether a channel is marked favorite.
func (s *Store) IsFavorite(ctx context.Context, channelID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT COUNT(*) FROM favorites WHERE channel_id = ?`, channelID)
	if err != nil {
		return false, fmt.Errorf("store: check favorite: %w", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return false, nil
	}
	return asInt(rows.Values[0][0]) > 0, nil
}

// FavoriteIDs returns the set of favorited channel IDs.
func (s *Store) FavoriteIDs(ctx context.Context) (map[string]bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT channel_id FROM favorites`)
	if err != nil {
		return nil, fmt.Errorf("store: list favorites: %w", err)
	}
	out := make(map[string]bool, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) > 0 {
			out[asString(row[0])] = true
		}
	}
	return out, nil
}

// ListFavoriteChannels returns favorited channels that still have a cache entry,
// in channel-cache order (configuration order, then playlist order), not in
// added_at order, matching the legacy favorites screen.
func (s *Store) ListFavoriteChannels(ctx context.Context) ([]model.Channel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT cc.channel_id, cc.name, cc.stream_url,
			COALESCE(cc.logo_url, ''), COALESCE(cc.category, ''), cc.config_id
		FROM channel_cache cc
		JOIN configurations c ON c.id = cc.config_id
		WHERE cc.channel_id IN (SELECT channel_id FROM favorites)
		ORDER BY c.order_index ASC, c.created_at DESC, cc.rowid ASC`)
	if err != nil {
		return nil, fmt.Errorf("store: list favorite channels: %w", err)
	}
	return channelsFromRows(rows, 6), nil
}

// --- history ---

// RecordWatched records or updates when a channel was watched.
func (s *Store) RecordWatched(ctx context.Context, channelID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Execute(ctx, `INSERT INTO history (channel_id, watched_at) VALUES (?, ?)
		ON CONFLICT(channel_id) DO UPDATE SET watched_at = excluded.watched_at`,
		channelID, model.FormatTimestamp(s.now()))
	if err != nil {
		return fmt.Errorf("store: record watched: %w", err)
	}
	return nil
}

// ListHistory returns watched channels that still exist in the channel cache,
// most recently watched first. Channels whose cache disappeared are skipped,
// as in the legacy history screen.
func (s *Store) ListHistory(ctx context.Context) ([]model.HistoryEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT cc.channel_id, cc.name, cc.stream_url,
			COALESCE(cc.logo_url, ''), COALESCE(cc.category, ''), cc.config_id, h.watched_at
		FROM history h
		JOIN channel_cache cc ON cc.channel_id = h.channel_id
		ORDER BY h.watched_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("store: list history: %w", err)
	}
	out := make([]model.HistoryEntry, 0, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) < 7 {
			continue
		}
		out = append(out, model.HistoryEntry{
			Channel: model.Channel{
				ID:        asString(row[0]),
				Name:      asString(row[1]),
				StreamURL: asString(row[2]),
				LogoURL:   asString(row[3]),
				Category:  asString(row[4]),
				ConfigID:  asString(row[5]),
			},
			WatchedAt: asString(row[6]),
		})
	}
	return out, nil
}

// ClearHistory removes all watch history.
func (s *Store) ClearHistory(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Execute(ctx, `DELETE FROM history`); err != nil {
		return fmt.Errorf("store: clear history: %w", err)
	}
	return nil
}

// --- channel cache ---

// SaveChannels replaces the cached channel list of a configuration. The
// delete and inserts run in one transaction, so a crash never leaves half a
// playlist cached.
func (s *Store) SaveChannels(ctx context.Context, configID string, channels []model.Channel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cachedAt := model.FormatTimestamp(s.now())
	err := s.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		if _, err := tx.Execute(`DELETE FROM channel_cache WHERE config_id = ?`, configID); err != nil {
			return err
		}
		for i := range channels {
			ch := &channels[i]
			if _, err := tx.Execute(`INSERT OR REPLACE INTO channel_cache
				(config_id, channel_id, name, stream_url, logo_url, category, cached_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)`,
				configID, ch.ID, ch.Name, ch.StreamURL, nullable(ch.LogoURL), nullable(ch.Category), cachedAt); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("store: save channels: %w", err)
	}
	return nil
}

// LoadChannels returns the cached channels of a configuration in playlist
// order. It returns an empty slice when nothing is cached.
func (s *Store) LoadChannels(ctx context.Context, configID string) ([]model.Channel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT channel_id, name, stream_url,
			COALESCE(logo_url, ''), COALESCE(category, ''), config_id
		FROM channel_cache WHERE config_id = ? ORDER BY rowid ASC`, configID)
	if err != nil {
		return nil, fmt.Errorf("store: load channels: %w", err)
	}
	return channelsFromRows(rows, 6), nil
}

// HasCache reports whether a configuration has at least one cached channel.
func (s *Store) HasCache(ctx context.Context, configID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT COUNT(*) FROM channel_cache WHERE config_id = ?`, configID)
	if err != nil {
		return false, fmt.Errorf("store: check cache: %w", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return false, nil
	}
	return asInt(rows.Values[0][0]) > 0, nil
}

// GetCacheTimestamp returns when the configuration's cache was written, or ""
// when there is no cache.
func (s *Store) GetCacheTimestamp(ctx context.Context, configID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT cached_at FROM channel_cache WHERE config_id = ? ORDER BY rowid ASC LIMIT 1`, configID)
	if err != nil {
		return "", fmt.Errorf("store: cache timestamp: %w", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return "", nil
	}
	return asString(rows.Values[0][0]), nil
}

// ClearChannelCache removes the cached channels of one configuration.
func (s *Store) ClearChannelCache(ctx context.Context, configID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Execute(ctx, `DELETE FROM channel_cache WHERE config_id = ?`, configID); err != nil {
		return fmt.Errorf("store: clear channel cache: %w", err)
	}
	return nil
}

// ClearAllChannelCaches removes every cached channel list. Favorites, history
// and configurations remain.
func (s *Store) ClearAllChannelCaches(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Execute(ctx, `DELETE FROM channel_cache`); err != nil {
		return fmt.Errorf("store: clear channel caches: %w", err)
	}
	return nil
}

func channelsFromRows(rows sqlite.Rows, n int) []model.Channel {
	out := make([]model.Channel, 0, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) < n {
			continue
		}
		out = append(out, model.Channel{
			ID:        asString(row[0]),
			Name:      asString(row[1]),
			StreamURL: asString(row[2]),
			LogoURL:   asString(row[3]),
			Category:  asString(row[4]),
			ConfigID:  asString(row[5]),
		})
	}
	return out
}

// --- settings ---

// GetSetting returns a stored setting and whether it exists.
func (s *Store) GetSetting(ctx context.Context, key string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(ctx, `SELECT value FROM settings WHERE key = ?`, key)
	if err != nil {
		return "", false, fmt.Errorf("store: get setting: %w", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return "", false, nil
	}
	return asString(rows.Values[0][0]), true, nil
}

// SetSetting inserts or updates a setting.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Execute(ctx, `INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	if err != nil {
		return fmt.Errorf("store: set setting: %w", err)
	}
	return nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func asString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case []byte:
		return string(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		if x {
			return "true"
		}
		return "false"
	}
	return fmt.Sprint(v)
}

func asInt(v any) int {
	switch x := v.(type) {
	case int64:
		return int(x)
	case int:
		return x
	case float64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(x)
		return n
	case []byte:
		n, _ := strconv.Atoi(string(x))
		return n
	}
	return 0
}
