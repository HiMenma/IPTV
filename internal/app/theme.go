package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"iptvplayer/internal/model"
)

// almaPalette mirrors the palette of the legacy Flutter Alma design system.
type almaPalette struct {
	Dark bool

	Background              s.Color
	Foreground              s.Color
	Card                    s.Color
	Primary                 s.Color
	PrimaryForeground       s.Color
	Secondary               s.Color
	Accent                  s.Color
	Muted                   s.Color
	MutedForeground         s.Color
	Destructive             s.Color
	Border                  s.Color
	Input                   s.Color
	Ring                    s.Color
	Sidebar                 s.Color
	SidebarForeground       s.Color
	SidebarAccent           s.Color
	SidebarAccentForeground s.Color
	SidebarBorder           s.Color
	Scrollbar               s.Color
	Sel                     s.Color
	CardEdge                s.Color
	RowForeground           s.Color
	Success                 s.Color
}

var (
	almaLight = &almaPalette{
		Background:              s.Hex("#F4F4F6"),
		Foreground:              s.Hex("#1C1C21"),
		Card:                    s.Hex("#FFFFFF"),
		Primary:                 s.Hex("#45474E"),
		PrimaryForeground:       s.Hex("#FFFFFF"),
		Secondary:               s.Hex("#F1F1F4"),
		Accent:                  s.Hex("#E9E9EE"),
		Muted:                   s.Hex("#F1F1F4"),
		MutedForeground:         s.Hex("#85858D"),
		Destructive:             s.Hex("#D64545"),
		Border:                  s.Hex("#E3E3E8"),
		Input:                   s.Hex("#E3E3E8"),
		Ring:                    s.Hex("#45474E"),
		Sidebar:                 s.Hex("#F4F4F6"),
		SidebarForeground:       s.Hex("#4B4B53"),
		SidebarAccent:           s.Hex("#FFFFFF"),
		SidebarAccentForeground: s.Hex("#1C1C21"),
		SidebarBorder:           s.Hex("#E3E3E8"),
		Scrollbar:               s.Hex("#B9B9C2"),
		Sel:                     s.Hex("#ECECEF"),
		CardEdge:                s.Hex("#E3E3E8"),
		RowForeground:           s.Hex("#4B4B53"),
		Success:                 s.Hex("#62846D"),
	}
	almaDark = &almaPalette{
		Dark:                    true,
		Background:              s.Hex("#1A1A1E"),
		Foreground:              s.Hex("#EDEDF1"),
		Card:                    s.Hex("#232327"),
		Primary:                 s.Hex("#C6C8CE"),
		PrimaryForeground:       s.Hex("#17181B"),
		Secondary:               s.Hex("#2D2D33"),
		Accent:                  s.Hex("#36363D"),
		Muted:                   s.Hex("#2D2D33"),
		MutedForeground:         s.Hex("#8B8B94"),
		Destructive:             s.Hex("#F28B82"),
		Border:                  s.Hex("#333339"),
		Input:                   s.Hex("#333339"),
		Ring:                    s.Hex("#C6C8CE"),
		Sidebar:                 s.Hex("#1A1A1E"),
		SidebarForeground:       s.Hex("#B9B9C1"),
		SidebarAccent:           s.Hex("#232327"),
		SidebarAccentForeground: s.Hex("#EDEDF1"),
		SidebarBorder:           s.Hex("#333339"),
		Scrollbar:               s.Hex("#56565F"),
		Sel:                     s.Hex("#2F3035"),
		CardEdge:                s.Hex("#333339"),
		RowForeground:           s.Hex("#B9B9C1"),
		Success:                 s.Hex("#8DB19A"),
	}
	almaSoftDark = &almaPalette{
		Dark:                    true,
		Background:              s.Hex("#222226"),
		Foreground:              s.Hex("#E2E2E7"),
		Card:                    s.Hex("#2A2A2F"),
		Primary:                 s.Hex("#C6C8CE"),
		PrimaryForeground:       s.Hex("#17181B"),
		Secondary:               s.Hex("#34343A"),
		Accent:                  s.Hex("#3C3C43"),
		Muted:                   s.Hex("#34343A"),
		MutedForeground:         s.Hex("#96969F"),
		Destructive:             s.Hex("#F28B82"),
		Border:                  s.Hex("#3A3A41"),
		Input:                   s.Hex("#3A3A41"),
		Ring:                    s.Hex("#C6C8CE"),
		Sidebar:                 s.Hex("#222226"),
		SidebarForeground:       s.Hex("#B9B9C1"),
		SidebarAccent:           s.Hex("#2A2A2F"),
		SidebarAccentForeground: s.Hex("#E2E2E7"),
		SidebarBorder:           s.Hex("#3A3A41"),
		Scrollbar:               s.Hex("#5C5C66"),
		Sel:                     s.Hex("#37373D"),
		CardEdge:                s.Hex("#3A3A41"),
		RowForeground:           s.Hex("#B9B9C1"),
		Success:                 s.Hex("#8DB19A"),
	}
)

func (p *almaPalette) uiTheme() *ui.Theme {
	t := ui.LightTheme()
	if p.Dark {
		t = ui.DarkTheme()
	}
	t.Dark = p.Dark
	t.Background = p.Background
	t.Surface = p.Card
	t.SurfaceHover = p.Muted
	t.SurfacePressed = p.Sel
	t.Border = p.Border
	t.Text = p.Foreground
	t.TextMuted = p.MutedForeground
	t.Accent = p.Primary
	t.AccentHover = p.Primary.Mix(p.Foreground, 0.12)
	t.AccentPressed = p.Primary.Mix(p.Background, 0.18)
	t.AccentText = p.PrimaryForeground
	t.InactiveAccent = p.MutedForeground
	t.Danger = p.Destructive
	t.Warning = p.Destructive
	t.Success = p.Success
	t.Selection = p.Sel
	t.Focus = p.Ring
	t.FocusRingWidth = 1.5
	t.FocusRingOffset = 1
	t.Scrollbar = p.Scrollbar
	t.ScrollbarWidth = 4
	t.BorderStrong = p.Border.Mix(p.Foreground, 0.25)
	t.Inverse = p.Card
	t.InverseText = p.Foreground
	t.MenuHighlight = p.Sel
	t.MenuHighlightText = p.Foreground
	t.Radius = 7
	t.FontSize = 13
	t.Spacing = 4
	return t
}

// pal returns the palette matching the theme currently shown. Reading the
// window theme binds the caller to theme changes.
func (a *App) pal() *almaPalette {
	t := ui.Current().Theme()
	if !t.Dark {
		return almaLight
	}
	if a.themePref.Get() == themeDark {
		return almaDark
	}
	return almaSoftDark
}

// SVG icons (Lucide-style outlines) used across the UI.
func svgIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

func svgFilled(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" stroke="none">` + shapes + `</svg>`))
}

var (
	iconTV          = svgIcon(`<rect x="2" y="7" width="20" height="14" rx="2"/><path d="m17 2-5 5-5-5"/>`)
	iconTVOff       = svgIcon(`<path d="M2 7h13l5 5v9H2z"/><path d="m17 2-5 5-5-5"/><path d="m2 2 20 20"/>`)
	iconHeart       = svgIcon(`<path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/>`)
	iconHeartFilled = svgFilled(`<path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/>`)
	iconHistory     = svgIcon(`<path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l3 2"/>`)
	iconLink        = svgIcon(`<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7"/><path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7"/>`)
	iconFolder      = svgIcon(`<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`)
	iconServer      = svgIcon(`<rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/>`)
	iconPlay        = svgIcon(`<path d="M7 4.5v15l12-7.5z"/>`)
	iconPlayCircle  = svgIcon(`<circle cx="12" cy="12" r="9"/><path d="m10 8 6 4-6 4z"/>`)
	iconSearch      = svgIcon(`<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>`)
	iconGrid        = svgIcon(`<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>`)
	iconList        = svgIcon(`<path d="M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01"/>`)
	iconRefresh     = svgIcon(`<path d="M21 12a9 9 0 0 1-15 6.7L3 16"/><path d="M3 21v-5h5"/><path d="M3 12a9 9 0 0 1 15-6.7L21 8"/><path d="M21 3v5h-5"/>`)
	iconEdit        = svgIcon(`<path d="M15 5l4 4M4 20l1-4.5L16.5 4a2.1 2.1 0 0 1 3 3L8 18.5z"/>`)
	iconTrash       = svgIcon(`<path d="M3 6h18M8 6V4h8v2M6 6l1 14h10l1-14M10 11v5M14 11v5"/>`)
	iconPlus        = svgIcon(`<path d="M12 5v14M5 12h14"/>`)
	iconBack        = svgIcon(`<path d="M19 12H5M11 18l-6-6 6-6"/>`)
	iconClose       = svgIcon(`<path d="M18 6 6 18M6 6l12 12"/>`)
	iconCheck       = svgIcon(`<path d="M20 6 9 17l-5-5"/>`)
	iconDownload    = svgIcon(`<path d="M12 3v12M7 10l5 5 5-5M5 21h14"/>`)
	iconError       = svgIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 8v5M12 16h.01"/>`)
	iconCheckCircle = svgIcon(`<circle cx="12" cy="12" r="9"/><path d="m8 12 3 3 5-6"/>`)
	iconPause       = svgIcon(`<path d="M8 5v14M16 5v14"/>`)
	iconSearchOff   = svgIcon(`<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5M8 11h6"/>`)
	iconLock        = svgIcon(`<rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>`)
	iconPerson      = svgIcon(`<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>`)
	iconFile        = svgIcon(`<path d="M6 3h8l4 4v14H6z"/><path d="M14 3v4h4"/>`)
	iconComputer    = svgIcon(`<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/>`)
	iconDot         = svgIcon(`<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>`)
)

func configTypeIcon(t model.ConfigType) *ui.SVG {
	switch t {
	case model.ConfigXtream:
		return iconServer
	case model.ConfigM3ULocal:
		return iconFolder
	case model.ConfigDirectLink:
		return iconPlayCircle
	default:
		return iconLink
	}
}

// iconButton is a borderless icon-only action like the legacy IconButton.
func (a *App) iconButton(icon *ui.SVG, label string, onClick func()) ui.Element {
	return ui.Row().Style(
		s.Width(32), s.Height(32), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(label).Tooltip(label).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.FontSize(18), s.TextColor(func() s.Color { return a.pal().RowForeground }))
	})
}

func (a *App) iconButtonColored(icon *ui.SVG, label string, color func() s.Color, onClick func()) ui.Element {
	return ui.Row().Style(
		s.Width(32), s.Height(32), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(label).Tooltip(label).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.FontSize(18), s.TextColor(color))
	})
}

func (a *App) iconButtonFunc(icon func() *ui.SVG, label func() string, onClick func()) ui.Element {
	return ui.Row().Style(
		s.Width(32), s.Height(32), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(label).Tooltip(label).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.FontSize(18), s.TextColor(func() s.Color { return a.pal().RowForeground }))
	})
}

// chip is a legacy ChoiceChip: a small rounded toggle with a border.
func (a *App) chip(label string, selected func() bool, onClick func()) ui.Element {
	return ui.Row().Style(
		s.Height(30), s.Padding(0, 10), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.BorderWidth(1), s.NoShrink(true),
		s.BorderColor(func() s.Color { return a.pal().Border }),
		s.Background(func() s.Color {
			if selected() {
				return a.pal().Sel
			}
			return a.pal().Card
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Label(label).OnClick(onClick).Children(func() {
		ui.Text(label).Style(
			s.FontSize(11.5), s.FontWeight(s.Medium),
			s.TextColor(func() s.Color { return a.pal().Foreground }),
		)
	})
}

// pageHeader renders the legacy 52px AppBar with its bottom divider.
func (a *App) pageHeader(title string, actions func()) {
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(52), s.Padding(0, 16), s.Align(s.Center), s.Gap(8),
			s.Background(s.Palette.Background),
		).Children(func() {
			ui.Text(title).Style(
				s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
				s.MaxLines(1), s.Ellipsis("…"),
			)
			ui.Spacer().Style(s.Grow(1))
			if actions != nil {
				actions()
			}
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
	})
}

// inputStyle gives text fields the legacy filled, bordered look.
func inputStyle() s.Attr {
	return s.Of(
		s.Width(s.Fill), s.Background(s.Palette.SurfaceHover),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(7),
	)
}

// cardShadowAttr returns the subtle dark-mode shadow the legacy cards carry.
func (a *App) cardShadowAttr() s.Attr {
	return s.Shadow(func() s.BoxShadow {
		p := a.pal()
		if !p.Dark {
			return s.BoxShadow{}
		}
		alpha := float32(0.30)
		if p == almaSoftDark {
			alpha = 0.25
		}
		return s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, alpha)}
	})
}
