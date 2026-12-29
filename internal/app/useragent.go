package app

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"iptvplayer/internal/redact"
	"iptvplayer/internal/relay"
)

const (
	settingUserAgent = "user_agent"
	settingReferer   = "referer"
	settingCookie    = "cookie"
)

func hasControlChars(v string) bool {
	for _, r := range v {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// validateUserAgent checks a value typed in the UI and returns the trimmed
// value or a user-facing error message.
func validateUserAgent(raw string) (string, string) {
	ua := strings.TrimSpace(raw)
	if ua == "" {
		return "", "User-Agent cannot be empty"
	}
	if strings.ContainsAny(ua, "\r\n") {
		return "", "User-Agent cannot contain line breaks"
	}
	if hasControlChars(ua) {
		return "", "User-Agent contains invalid characters"
	}
	if utf8.RuneCountInString(ua) > relay.MaxUserAgentLength {
		return "", fmt.Sprintf("User-Agent must be %d characters or less", relay.MaxUserAgentLength)
	}
	return ua, ""
}

// validateReferer checks an optional Referer value. An empty value is valid
// and disables the header.
func validateReferer(raw string) (string, string) {
	ref := strings.TrimSpace(raw)
	if ref == "" {
		return "", ""
	}
	if strings.ContainsAny(ref, "\r\n") {
		return "", "Referer cannot contain line breaks"
	}
	if hasControlChars(ref) {
		return "", "Referer contains invalid characters"
	}
	if utf8.RuneCountInString(ref) > relay.MaxRefererLength {
		return "", fmt.Sprintf("Referer must be %d characters or less", relay.MaxRefererLength)
	}
	u, err := url.Parse(ref)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || strings.ContainsAny(ref, " \t") {
		return "", "Referer must be a valid http:// or https:// URL"
	}
	return ref, ""
}

// validateCookie checks an optional Cookie value. An empty value is valid and
// disables the header.
func validateCookie(raw string) (string, string) {
	ck := strings.TrimSpace(raw)
	if ck == "" {
		return "", ""
	}
	if strings.ContainsAny(ck, "\r\n") {
		return "", "Cookie cannot contain line breaks"
	}
	if hasControlChars(ck) {
		return "", "Cookie contains invalid characters"
	}
	if utf8.RuneCountInString(ck) > relay.MaxCookieLength {
		return "", fmt.Sprintf("Cookie must be %d characters or less", relay.MaxCookieLength)
	}
	return ck, ""
}

func (a *App) headersSummary() string {
	ref := a.referer.Get()
	if ref == "" {
		ref = "(none)"
	}
	ck := "not set"
	if a.cookie.Get() != "" {
		ck = "set"
	}
	return "User-Agent: " + a.userAgent.Get() + "\nReferer: " + ref + "\nCookie: " + ck
}

func (a *App) openHeadersDialog() {
	a.uaInput.Set(a.userAgent.Peek())
	a.refererInput.Set(a.referer.Peek())
	a.cookieInput.Set(a.cookie.Peek())
	a.headersError.Set("")
	a.headersOpen.Set(true)
}

func (a *App) saveHeaders() {
	ua, msg := validateUserAgent(a.uaInput.Get())
	if msg != "" {
		a.headersError.Set(msg)
		return
	}
	ref, msg := validateReferer(a.refererInput.Get())
	if msg != "" {
		a.headersError.Set(msg)
		return
	}
	ck, msg := validateCookie(a.cookieInput.Get())
	if msg != "" {
		a.headersError.Set(msg)
		return
	}

	a.userAgent.Set(ua)
	a.referer.Set(ref)
	a.cookie.Set(ck)
	if a.relay != nil {
		a.relay.SetHeaders(relay.HeaderConfig{UserAgent: ua, Referer: ref, Cookie: ck})
	}
	a.headersError.Set("")
	a.headersOpen.Set(false)

	st := a.store
	ctx := a.dbCtx
	if st == nil || ctx == nil {
		return
	}
	uiCtx := a.uiCtx
	values := [][2]string{
		{settingUserAgent, ua},
		{settingReferer, ref},
		{settingCookie, ck},
	}
	go func() {
		for _, kv := range values {
			if err := st.SetSetting(ctx, kv[0], kv[1]); err != nil {
				if uiCtx != nil {
					uiCtx.Post(func() {
						a.toast("Failed to save playback headers: " + redact.Text(err.Error()))
					})
				}
				return
			}
		}
	}()
}

func (a *App) headersDialog() {
	ui.Dialog(a.headersOpen, func(panel ui.Element) {
		panel.Style(s.Width(520))
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Text("Playback Headers").Style(s.FontSize(18), s.FontWeight(s.Bold))
			ui.Text("Sent with every playback request, including HLS manifests and segments.").Style(
				s.FontSize(12), s.TextColor(s.Palette.TextMuted),
			)
			ui.Text("User-Agent").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.uaInput).Placeholder(relay.DefaultUserAgent).OnSubmit(a.saveHeaders).Style(s.Width(s.Fill))
			ui.Text("Referer (optional)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.refererInput).Placeholder("https://example.com/").OnSubmit(a.saveHeaders).Style(s.Width(s.Fill))
			ui.Text("Cookie (optional)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.cookieInput).Placeholder("name=value; other=value").OnSubmit(a.saveHeaders).Style(s.Width(s.Fill))
			ui.Show(func() bool { return a.headersError.Get() != "" }, func() {
				ui.Text(a.headersError).Style(s.TextColor(s.Palette.Danger), s.FontSize(12), s.MaxLines(2))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Button("Reset to default").OnClick(func() {
					a.uaInput.Set(relay.DefaultUserAgent)
					a.refererInput.Set("")
					a.cookieInput.Set("")
					a.headersError.Set("")
				})
				ui.Spacer().Style(s.Grow(1))
				ui.Button("Cancel").OnClick(func() { a.headersOpen.Set(false) })
				ui.PrimaryButton("Save").OnClick(a.saveHeaders)
			})
		})
	})
}
