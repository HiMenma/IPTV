// Package m3u parses and exports extended M3U playlists.
package m3u

import (
	"errors"
	"regexp"
	"strings"

	"iptvplayer/internal/idutil"
	"iptvplayer/internal/model"
)

// ErrMissingHeader is returned when the first line is not #EXTM3U.
var ErrMissingHeader = errors.New("Invalid M3U format: Missing #EXTM3U header")

var (
	logoPattern  = regexp.MustCompile(`(?i)tvg-logo="([^"]*)"`)
	groupPattern = regexp.MustCompile(`(?i)group-title="([^"]*)"`)
)

// Parse decodes playlist text into channels for configID. Channels keep their
// original order and are not deduplicated. Entries without a name are skipped.
// The configID is part of each channel's deterministic UUIDv5 ID, so IDs stay
// stable across reloads of the same configuration.
func Parse(content, configID string) ([]model.Channel, error) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || !strings.HasPrefix(strings.TrimSpace(lines[0]), "#EXTM3U") {
		return nil, ErrMissingHeader
	}

	channels := make([]model.Channel, 0, estimateChannels(content))
	currentExtinf := ""
	hasExtinf := false

	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			// Blank lines do not end a pending #EXTINF block.
			continue
		}
		if strings.HasPrefix(line, "#EXTINF:") {
			currentExtinf = line
			hasExtinf = true
			continue
		}
		if strings.HasPrefix(line, "#") {
			// Other directives (e.g. #EXTVLCOPT) between #EXTINF and the
			// stream URL are ignored and keep the pending entry.
			continue
		}
		if !hasExtinf {
			continue
		}

		extinf := currentExtinf
		urlLine := line
		currentExtinf = ""
		hasExtinf = false

		comma := strings.LastIndexByte(extinf, ',')
		if comma < 0 {
			continue
		}
		name := strings.TrimSpace(extinf[comma+1:])
		if name == "" {
			continue
		}

		logo := matchAttr(logoPattern, extinf)
		category := matchAttr(groupPattern, extinf)
		channels = append(channels, model.Channel{
			ID:        idutil.NewV5(idutil.NamespaceDNS, configID+":"+name+":"+urlLine),
			Name:      name,
			StreamURL: urlLine,
			LogoURL:   logo,
			Category:  category,
			ConfigID:  configID,
		})
	}
	return channels, nil
}

func estimateChannels(content string) int {
	// Roughly three lines per channel; capping keeps the hint harmless on
	// both tiny and huge files.
	n := strings.Count(content, "\n") / 3
	if n > 100000 {
		n = 100000
	}
	return n
}

func matchAttr(re *regexp.Regexp, line string) string {
	m := re.FindStringSubmatch(line)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

// Export renders channels as an extended M3U playlist. An empty logo or
// category omits the corresponding attribute, matching the legacy exporter.
func Export(channels []model.Channel) string {
	var b strings.Builder
	b.Grow(64 + len(channels)*96)
	b.WriteString("#EXTM3U\n")
	for _, ch := range channels {
		b.WriteString(`#EXTINF:-1 tvg-name="`)
		b.WriteString(escapeAttr(ch.Name))
		b.WriteByte('"')
		if ch.LogoURL != "" {
			b.WriteString(` tvg-logo="`)
			b.WriteString(escapeAttr(ch.LogoURL))
			b.WriteByte('"')
		}
		if ch.Category != "" {
			b.WriteString(` group-title="`)
			b.WriteString(escapeAttr(ch.Category))
			b.WriteByte('"')
		}
		b.WriteByte(',')
		b.WriteString(stripLineBreaks(ch.Name))
		b.WriteByte('\n')
		b.WriteString(stripLineBreaks(ch.StreamURL))
		b.WriteByte('\n')
	}
	return b.String()
}

func escapeAttr(s string) string {
	s = stripLineBreaks(s)
	return strings.ReplaceAll(s, `"`, "&quot;")
}

func stripLineBreaks(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
