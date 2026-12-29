// Package app builds the MyGo desktop UI for IPTV Player.
package app

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"iptvplayer/internal/model"
	"iptvplayer/internal/player"
	"iptvplayer/internal/redact"
	"iptvplayer/internal/relay"
	"iptvplayer/internal/source"
	"iptvplayer/internal/store"
)

const (
	tabPlaylists = "playlists"
	tabFavorites = "favorites"
	tabHistory   = "history"
	pageHome     = "home"
	pagePlayer   = "player"

	allCategories = "__all__"
	themeSystem   = "system"
	themeLight    = "light"
	themeDark     = "dark"
	themeSoftDark = "soft_dark"
)

// App is the window state. All signals and video players are touched only on
// the main thread; background work posts its results back through uiCtx.Post.
type App struct {
	store  *store.Store
	loader *source.Loader

	dbCtx  context.Context
	cancel context.CancelFunc

	uiCtx *ui.Context
	win   *mygo.Window

	initErr       string
	booted        bool
	bootScheduled bool

	// Navigation and theme.
	tab       *ui.Signal[string]
	themePref *ui.Signal[string]

	// Playback headers: signals for the UI, relay for the HTTP headers.
	relay        *relay.Server
	userAgent    *ui.Signal[string]
	referer      *ui.Signal[string]
	cookie       *ui.Signal[string]
	headersOpen  *ui.Signal[bool]
	uaInput      *ui.Signal[string]
	refererInput *ui.Signal[string]
	cookieInput  *ui.Signal[string]
	headersError *ui.Signal[string]

	// Configurations and channel browser.
	configs          *ui.Signal[[]model.Configuration]
	selectedConfigID *ui.Signal[string]
	channels         *ui.Signal[[]model.Channel]
	filtered         *ui.Signal[[]model.Channel]
	query            *ui.Signal[string]
	category         *ui.Signal[string]
	categories       *ui.Signal[[]string]
	favOnly          *ui.Signal[bool]
	viewMode         *ui.Signal[string]
	selectionMode    *ui.Signal[bool]
	selectedSet      *ui.Set[string]
	loading          *ui.Signal[bool]
	loadError        *ui.Signal[string]
	favorites        *ui.Signal[[]model.Channel]
	favSet           *ui.Set[string]
	history          *ui.Signal[[]model.HistoryEntry]

	// Main-thread bookkeeping for the channel browser.
	loadSeq int

	// Configuration form dialog.
	formOpen     *ui.Signal[bool]
	formSaving   *ui.Signal[bool]
	formName     *ui.Signal[string]
	formType     *ui.Signal[string]
	formURL      *ui.Signal[string]
	formServer   *ui.Signal[string]
	formUser     *ui.Signal[string]
	formPass     *ui.Signal[string]
	formFile     *ui.Signal[string]
	formError    *ui.Signal[string]
	editingID    string
	editingType  model.ConfigType
	editingCreds string

	// Delete confirmation dialog.
	deleteOpen    *ui.Signal[bool]
	deleteMessage *ui.Signal[string]
	deleteID      string

	// Playback.
	page            *ui.Signal[string]
	player          *ui.Signal[videoHandle]
	nowPlaying      *ui.Signal[model.Channel]
	pState          *ui.Signal[int]
	pMsg            *ui.Signal[string]
	pPlaying        *ui.Signal[bool]
	pBuffering      *ui.Signal[bool]
	machine         *player.Machine
	wakeRelease     func()
	historyRecorded bool

	// playGen invalidates the watchdog poll loop when the player closes.
	playGen int
}

func newSliceSignal[T comparable](initial []T) *ui.Signal[[]T] {
	return ui.NewSignalFunc[[]T](initial, func(a, b []T) bool { return slices.Equal(a, b) })
}

func newApp() *App {
	a := &App{
		loader:           source.NewLoader(),
		tab:              ui.NewSignal(tabPlaylists),
		themePref:        ui.NewSignal(themeSystem),
		userAgent:        ui.NewSignal(relay.DefaultUserAgent),
		referer:          ui.NewSignal(""),
		cookie:           ui.NewSignal(""),
		headersOpen:      ui.NewSignal(false),
		uaInput:          ui.NewSignal(""),
		refererInput:     ui.NewSignal(""),
		cookieInput:      ui.NewSignal(""),
		headersError:     ui.NewSignal(""),
		configs:          newSliceSignal([]model.Configuration{}),
		selectedConfigID: ui.NewSignal(""),
		channels:         newSliceSignal([]model.Channel{}),
		filtered:         newSliceSignal([]model.Channel{}),
		query:            ui.NewSignal(""),
		category:         ui.NewSignal(allCategories),
		categories:       newSliceSignal([]string{allCategories}),
		favOnly:          ui.NewSignal(false),
		viewMode:         ui.NewSignal("list"),
		selectionMode:    ui.NewSignal(false),
		selectedSet:      ui.NewSet[string](),
		loading:          ui.NewSignal(false),
		loadError:        ui.NewSignal(""),
		favorites:        newSliceSignal([]model.Channel{}),
		favSet:           ui.NewSet[string](),
		history:          newSliceSignal([]model.HistoryEntry{}),
		formOpen:         ui.NewSignal(false),
		formSaving:       ui.NewSignal(false),
		formName:         ui.NewSignal(""),
		formType:         ui.NewSignal(string(model.ConfigM3UNetwork)),
		formURL:          ui.NewSignal(""),
		formServer:       ui.NewSignal(""),
		formUser:         ui.NewSignal(""),
		formPass:         ui.NewSignal(""),
		formFile:         ui.NewSignal(""),
		formError:        ui.NewSignal(""),
		deleteOpen:       ui.NewSignal(false),
		deleteMessage:    ui.NewSignal(""),
		page:             ui.NewSignal(pageHome),
		player:           ui.NewSignal[videoHandle](nil),
		pPlaying:         ui.NewSignal(false),
		pBuffering:       ui.NewSignal(false),
		nowPlaying:       ui.NewSignal(model.Channel{}),
		pState:           ui.NewSignal(int(player.StateIdle)),
		pMsg:             ui.NewSignal(""),
		machine:          player.New(nil),
	}
	return a
}

// Run starts the MyGo application and blocks until it exits.
func Run() error {
	mygo.App.SetName("IPTV Player")
	a := newApp()
	mygo.App.WhenReady(func() {
		if err := a.start(); err != nil {
			log.Printf("iptvplayer: start: %v", err)
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "IPTV Player",
			Width:     1360,
			Height:    820,
			MinWidth:  1080,
			MinHeight: 640,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.win = win
		win.OnClosed(a.shutdown)
	})
	return mygo.App.Run()
}

// start opens the database, heals its schema and loads persisted state. It
// runs once the app is ready and before the window is created.
func (a *App) start() error {
	a.dbCtx, a.cancel = context.WithCancel(context.Background())

	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		a.initErr = "Unable to locate the user data directory: " + redact.Text(err.Error())
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.initErr = "Unable to create the user data directory: " + redact.Text(err.Error())
		return nil
	}
	dbPath := filepath.Join(dir, "iptv_player.db")
	st, err := store.Open(a.dbCtx, dbPath)
	if err != nil {
		a.initErr = "Unable to open the playlist database: " + redact.Text(err.Error())
		return nil
	}
	a.store = st

	pref := themeSystem
	if v, ok, err := st.GetSetting(a.dbCtx, "theme"); err == nil && ok {
		switch v {
		case themeSystem, themeLight, themeDark, themeSoftDark:
			pref = v
		}
	}
	a.themePref.Set(pref)
	a.applyTheme(pref)

	ua := relay.DefaultUserAgent
	if v, ok, err := st.GetSetting(a.dbCtx, settingUserAgent); err == nil && ok {
		if valid, msg := validateUserAgent(v); msg == "" {
			ua = valid
		}
	}
	ref := ""
	if v, ok, err := st.GetSetting(a.dbCtx, settingReferer); err == nil && ok {
		if valid, msg := validateReferer(v); msg == "" {
			ref = valid
		}
	}
	ck := ""
	if v, ok, err := st.GetSetting(a.dbCtx, settingCookie); err == nil && ok {
		if valid, msg := validateCookie(v); msg == "" {
			ck = valid
		}
	}
	a.userAgent.Set(ua)
	a.referer.Set(ref)
	a.cookie.Set(ck)
	if srv, err := relay.NewWithHeaders(relay.HeaderConfig{UserAgent: ua, Referer: ref, Cookie: ck}); err != nil {
		log.Printf("iptvplayer: start playback relay: %v", err)
	} else {
		a.relay = srv
	}

	if configs, err := st.ListConfigurations(a.dbCtx); err == nil {
		a.configs.Set(configs)
	}
	if favs, err := st.ListFavoriteChannels(a.dbCtx); err == nil {
		a.favorites.Set(favs)
	}
	if ids, err := st.FavoriteIDs(a.dbCtx); err == nil {
		syncFavSet(a.favSet, ids)
	}
	if history, err := st.ListHistory(a.dbCtx); err == nil {
		a.history.Set(history)
	}
	return nil
}

// boot runs after the first frame so mutating signals is safe. It selects the
// first configuration and starts loading its channels.
func (a *App) boot() {
	if a.initErr != "" || a.booted {
		return
	}
	a.booted = true
	configs := a.configs.Peek()
	if len(configs) > 0 {
		a.selectConfig(configs[0], false)
	}
}

func (a *App) shutdown() {
	a.releaseWakeLock()
	a.closeVideo()
	if a.relay != nil {
		_ = a.relay.Close()
		a.relay = nil
	}
	if a.cancel != nil {
		a.cancel()
	}
	st := a.store
	if st != nil {
		go func() { _ = st.Close() }()
	}
}

// applyTheme selects the native window appearance and, once the window
// exists, the MyGo window theme built from the Alma palette.
func (a *App) applyTheme(pref string) {
	switch pref {
	case themeLight:
		mygo.Theme.SetSource(mygo.ThemeLight)
	case themeDark, themeSoftDark:
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
	a.applyWindowTheme(pref)
}

// applyWindowTheme only updates the window's MyGo palette/theme (safe inside
// a view and in headless testers, where mygo.Theme.SetSource is unavailable).
func (a *App) applyWindowTheme(pref string) {
	if a.uiCtx == nil {
		return
	}
	switch pref {
	case themeLight:
		a.uiCtx.SetTheme(almaLight.uiTheme())
	case themeDark:
		a.uiCtx.SetTheme(almaDark.uiTheme())
	case themeSoftDark:
		a.uiCtx.SetTheme(almaSoftDark.uiTheme())
	default:
		a.uiCtx.SetThemes(almaLight.uiTheme(), almaSoftDark.uiTheme())
	}
}

func themeLabel(pref string) string {
	switch pref {
	case themeLight:
		return "Light"
	case themeDark:
		return "Dark"
	case themeSoftDark:
		return "Soft dark"
	default:
		return "System"
	}
}

func (a *App) setTheme(pref string) {
	switch pref {
	case themeSystem, themeLight, themeDark, themeSoftDark:
	default:
		return
	}
	a.themePref.Set(pref)
	a.applyTheme(pref)
	st := a.store
	dbctx := a.dbCtx
	if st != nil {
		go func() { _ = st.SetSetting(dbctx, "theme", pref) }()
	}
}

func syncFavSet(set *ui.Set[string], ids map[string]bool) {
	keys := make([]string, 0, len(ids))
	for id := range ids {
		keys = append(keys, id)
	}
	set.Replace(keys...)
}

func (a *App) findConfig(id string) (model.Configuration, bool) {
	for _, cfg := range a.configs.Peek() {
		if cfg.ID == id {
			return cfg, true
		}
	}
	return model.Configuration{}, false
}

func (a *App) configIndex(id string) int {
	for i, cfg := range a.configs.Peek() {
		if cfg.ID == id {
			return i
		}
	}
	return -1
}

func (a *App) selectedConfig() (model.Configuration, bool) {
	return a.findConfig(a.selectedConfigID.Peek())
}

func (a *App) categoryLabel(v string) string {
	if v == allCategories {
		return "All categories"
	}
	return v
}

func (a *App) setChannels(list []model.Channel) {
	a.channels.Set(list)
	seen := make(map[string]bool)
	cats := make([]string, 0, 16)
	for _, ch := range list {
		if ch.Category != "" && !seen[ch.Category] {
			seen[ch.Category] = true
			cats = append(cats, ch.Category)
		}
	}
	slices.Sort(cats)
	options := make([]string, 0, len(cats)+1)
	options = append(options, allCategories)
	options = append(options, cats...)
	a.categories.Set(options)
	if cur := a.category.Peek(); cur != allCategories && !seen[cur] {
		a.category.Set(allCategories)
	}
}

func (a *App) errorView() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.TextColor(s.Palette.Text),
		s.Padding(32), s.Gap(12), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text("IPTV Player could not start").Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text(a.initErr).Style(s.TextColor(s.Palette.Danger), s.MaxLines(4), s.TextAlign(s.Center))
		ui.Text("Check permissions for the application data folder and restart.").Style(s.TextColor(s.Palette.TextMuted))
	})
}

func initialLetter(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "?"
	}
	runes := []rune(trimmed)
	return strings.ToUpper(string(runes[0]))
}

func (a *App) toast(msg string) {
	if a.uiCtx != nil {
		a.uiCtx.Toast(msg)
	}
}
