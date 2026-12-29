package m3u

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"iptvplayer/internal/idutil"
	"iptvplayer/internal/model"
)

func TestParseMissingHeader(t *testing.T) {
	// A UTF-8 BOM or leading blank line is not accepted by the legacy parser.
	for _, content := range []string{"", "\n#EXTM3U", "channel,url", "\ufeff#EXTM3U\n", "\n#EXTM3U\n"} {
		_, err := Parse(content, "cfg")
		if !errors.Is(err, ErrMissingHeader) {
			t.Errorf("Parse(%q) error = %v, want ErrMissingHeader", content, err)
		}
	}
	// Surrounding whitespace on the header line is trimmed before the check.
	if channels, err := Parse("  #EXTM3U  \n#EXTINF:-1,One\nhttp://s/1\n", "cfg"); err != nil || len(channels) != 1 {
		t.Fatalf("trimmed header rejected: %v %v", channels, err)
	}
}

func TestParseChannelsAndEdgeCases(t *testing.T) {
	content := "#EXTM3U url-tvg=\"http://epg\"\n" +
		"#EXTINF:-1 tvg-id=\"1\" tvg-logo=\"http://logo/1.png\" group-title=\"News\",News One\r\n" +
		"http://stream/1\n" +
		"\n" +
		"#EXTINF:-1 TVG-LOGO=\"http://logo/2.png\" GROUP-TITLE=\"Sports, Live\",  Sports Two  \n" +
		"#EXTVLCOPT:http-user-agent=VLC\n" +
		"http://stream/2\n" +
		"# a comment\n" +
		"#EXTINF:-1,Logo Empty\n" +
		"http://stream/3\n" +
		"#EXTINF:-1 tvg-logo=\"http://logo/4.png\",\n" +
		"http://stream/no-name\n" +
		"#EXTINF:-1 No Comma\n" +
		"http://stream/no-comma\n" +
		"http://stream/orphan\n" +
		"#EXTINF:-1,Duplicate\n" +
		"http://stream/dup\n" +
		"#EXTINF:-1,Duplicate\n" +
		"http://stream/dup\n"

	channels, err := Parse(content, "cfg-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(channels) != 5 {
		t.Fatalf("got %d channels, want 5: %+v", len(channels), channels)
	}
	first := channels[0]
	if first.Name != "News One" || first.StreamURL != "http://stream/1" || first.LogoURL != "http://logo/1.png" || first.Category != "News" || first.ConfigID != "cfg-1" {
		t.Fatalf("unexpected first channel: %+v", first)
	}
	wantID := idutil.NewV5(idutil.NamespaceDNS, "cfg-1:News One:http://stream/1")
	if first.ID != wantID {
		t.Fatalf("first ID = %s, want %s", first.ID, wantID)
	}
	second := channels[1]
	if second.Name != "Sports Two" || second.LogoURL != "http://logo/2.png" || second.Category != "Sports, Live" || second.StreamURL != "http://stream/2" {
		t.Fatalf("unexpected second channel: %+v", second)
	}
	third := channels[2]
	if third.Name != "Logo Empty" || third.LogoURL != "" || third.Category != "" {
		t.Fatalf("unexpected third channel: %+v", third)
	}
	// The empty-named entry and the entry without a comma consume their URLs
	// without producing channels; the orphan URL is ignored. Duplicates stay.
	fourth := channels[3]
	fifth := channels[4]
	if fourth.Name != "Duplicate" || fifth.Name != "Duplicate" || fourth.ID != fifth.ID || fourth.StreamURL != "http://stream/dup" {
		t.Fatalf("unexpected duplicate channels: %+v %+v", fourth, fifth)
	}
}

func TestParseBlankLineDoesNotResetExtinf(t *testing.T) {
	channels, err := Parse("#EXTM3U\n#EXTINF:-1,One\n\n\nhttp://stream/1\n", "cfg")
	if err != nil {
		t.Fatal(err)
	}
	if len(channels) != 1 || channels[0].Name != "One" {
		t.Fatalf("blank line reset pending EXTINF: %+v", channels)
	}
}

func TestExportFormatAndEscaping(t *testing.T) {
	channels := []model.Channel{
		{Name: `News "Live"`, StreamURL: "http://s/1", LogoURL: `http://l/1.png`, Category: "News"},
		{Name: "No\r\nLogo", StreamURL: "http://s/2"},
		{Name: "With Logo", StreamURL: "http://s/3", LogoURL: `http://l/"3".png`, Category: "Group\nA"},
	}
	got := Export(channels)
	want := "#EXTM3U\n" +
		"#EXTINF:-1 tvg-name=\"News &quot;Live&quot;\" tvg-logo=\"http://l/1.png\" group-title=\"News\",News \"Live\"\n" +
		"http://s/1\n" +
		"#EXTINF:-1 tvg-name=\"No Logo\",No Logo\n" +
		"http://s/2\n" +
		"#EXTINF:-1 tvg-name=\"With Logo\" tvg-logo=\"http://l/&quot;3&quot;.png\" group-title=\"Group A\",With Logo\n" +
		"http://s/3\n"
	if got != want {
		t.Fatalf("Export() = %q, want %q", got, want)
	}
	if Export(nil) != "#EXTM3U\n" {
		t.Fatalf("empty export = %q", Export(nil))
	}
	// Export then parse should preserve names and URLs (quotes in names survive
	// the trailing-text split; attributes escape quotes as &quot;).
	parsed, err := Parse(got, "cfg")
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 3 {
		t.Fatalf("round trip parsed %d channels", len(parsed))
	}
	if parsed[0].Name != `News "Live"` || parsed[1].Name != "No Logo" || parsed[2].LogoURL != `http://l/&quot;3&quot;.png` {
		t.Fatalf("round trip mismatch: %+v", parsed)
	}
}

func TestParseLargePlaylist(t *testing.T) {
	const count = 50000
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for i := 0; i < count; i++ {
		fmt.Fprintf(&b, "#EXTINF:-1 tvg-logo=\"http://logo/%d.png\" group-title=\"Group %d\",Channel %d\nhttp://stream/%d\n", i, i%100, i, i)
	}
	channels, err := Parse(b.String(), "big")
	if err != nil {
		t.Fatal(err)
	}
	if len(channels) != count {
		t.Fatalf("parsed %d channels, want %d", len(channels), count)
	}
	last := channels[count-1]
	if last.Name != "Channel 49999" || last.StreamURL != "http://stream/49999" || last.Category != "Group 99" || last.ConfigID != "big" {
		t.Fatalf("unexpected last channel: %+v", last)
	}
	if last.ID != idutil.NewV5(idutil.NamespaceDNS, "big:Channel 49999:http://stream/49999") {
		t.Fatalf("unexpected last ID: %s", last.ID)
	}
}
