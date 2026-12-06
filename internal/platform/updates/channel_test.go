package updates

import (
	"context"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// mixedFeed lists a beta on a channel of its own beside the default stream's releases, as the issue's reproduction does.
const mixedFeed = `<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
  <channel>
    <item>
      <sparkle:version>200</sparkle:version>
      <sparkle:shortVersionString>2.0.0-beta.1</sparkle:shortVersionString>
      <sparkle:channel>beta</sparkle:channel>
      <enclosure url="https://example.com/app-2.0.0-beta.1.deb" sparkle:edSignature="sig-beta" sparkle:sha256="sha-beta"/>
    </item>
    <item>
      <sparkle:version>150</sparkle:version>
      <sparkle:shortVersionString>1.5.0</sparkle:shortVersionString>
      <enclosure url="https://example.com/app-1.5.0.deb" sparkle:edSignature="sig-stable" sparkle:sha256="sha-stable"/>
    </item>
  </channel>
</rss>`

func TestParseAppcastItemsSkipsChannelsNotOptedInto(t *testing.T) {
	for _, c := range []struct {
		channel, want string
	}{
		{"", "150"},
		{"nightly", "150"},
		{"beta", "200"},
	} {
		items, err := ParseAppcastItems([]byte(mixedFeed), driver.UpdateRequest{Channel: c.channel}, time.Now())
		if err != nil || items[0].Build != c.want {
			t.Errorf("channel %q: items %+v, %v; want build %s", c.channel, items, err, c.want)
		}
	}
	onlyBeta := `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<sparkle:version>2</sparkle:version><sparkle:channel>beta</sparkle:channel><link>https://example.com/2</link></item></channel></rss>`
	if items, err := ParseAppcastItems([]byte(onlyBeta), driver.UpdateRequest{}, time.Now()); err != nil || len(items) != 0 {
		t.Errorf("a feed of only beta releases offered the default stream %+v, %v", items, err)
	}
}

// A release the request may not take yet is no newer version rather than a failed check, as Sparkle answers.
func TestFindAnswersNoneWhenEveryReleaseIsWithheld(t *testing.T) {
	onlyBeta := `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<sparkle:version>200</sparkle:version><sparkle:channel>beta</sparkle:channel><link>https://example.com/2</link></item></channel></rss>`
	phased := `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<pubDate>` + time.Now().UTC().Format(time.RFC1123Z) + `</pubDate><sparkle:version>200</sparkle:version><sparkle:phasedRolloutInterval>86400</sparkle:phasedRolloutInterval><link>https://example.com/2</link></item></channel></rss>`
	c := Config{App: "App", Version: "1.0.0", Build: "100", Feed: "https://example.com/appcast-linux_x64.xml"}
	for _, f := range []struct {
		name, body string
		r          driver.UpdateRequest
	}{
		{"a beta to the default stream", onlyBeta, driver.UpdateRequest{}},
		{"a phased release to a later group", phased, driver.UpdateRequest{Phased: true, RolloutID: 3}},
	} {
		serve(t, 200, f.body)
		if got := Find(context.Background(), c, f.r); got.Err != "" || got.Version != "" {
			t.Errorf("%s: %+v, want no newer version", f.name, got)
		}
	}
	serve(t, 200, `<rss><channel></channel></rss>`)
	if got := Find(context.Background(), c, driver.UpdateRequest{}); got.Err == "" {
		t.Errorf("an appcast with no release answered %+v without an error", got)
	}
}

func TestFindOffersChannelReleasesToOptedIn(t *testing.T) {
	serve(t, 200, mixedFeed)
	c := Config{App: "App", Version: "1.0.0", Build: "100", Feed: "https://example.com/appcast-linux_x64.xml", Key: "a2V5"}
	if got := Find(context.Background(), c, driver.UpdateRequest{}); got.Version != "1.5.0" || got.Download != "https://example.com/app-1.5.0.deb" {
		t.Errorf("default stream = %+v, want 1.5.0", got)
	}
	if got := Find(context.Background(), c, driver.UpdateRequest{Channel: "beta"}); got.Version != "2.0.0-beta.1" || got.Signature != "sig-beta" {
		t.Errorf("beta channel = %+v, want 2.0.0-beta.1", got)
	}
}

// phasedFeed rolls 1.1 out a day per group from its pubDate, over 1.0 on no rollout.
const phasedFeed = `<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
  <channel>
    <item>
      <pubDate>Tue, 01 Dec 2026 12:00:00 +0000</pubDate>
      <sparkle:version>11</sparkle:version>
      <sparkle:phasedRolloutInterval>86400</sparkle:phasedRolloutInterval>
      <link>https://example.com/1.1</link>
    </item>
    <item>
      <pubDate>Sun, 01 Nov 2026 12:00:00 +0000</pubDate>
      <sparkle:version>10</sparkle:version>
      <link>https://example.com/1.0</link>
    </item>
  </channel>
</rss>`

func TestParseAppcastItemsPhasedRollout(t *testing.T) {
	released := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		id     uint32
		after  time.Duration
		phased bool
		want   string
	}{
		{0, 0, true, "11"},
		{3, 0, true, "10"},
		{3, 3*24*time.Hour - time.Second, true, "10"},
		{3, 3 * 24 * time.Hour, true, "11"},
		// The group is the ID modulo RolloutGroups.
		{RolloutGroups + 1, 24 * time.Hour, true, "11"},
		{RolloutGroups*2 + 6, 5 * 24 * time.Hour, true, "10"},
		// A manual check takes the release at once.
		{6, 0, false, "11"},
	} {
		r := driver.UpdateRequest{Phased: c.phased, RolloutID: c.id}
		items, err := ParseAppcastItems([]byte(phasedFeed), r, released.Add(c.after))
		if err != nil || items[0].Build != c.want {
			t.Errorf("id %d, %v after, phased %v: items %+v, %v; want build %s", c.id, c.after, c.phased, items, err, c.want)
		}
	}
	// No date or a bad interval releases to every group, as Sparkle does.
	undated := `<rss xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel><item>
<sparkle:version>2</sparkle:version><sparkle:phasedRolloutInterval>86400</sparkle:phasedRolloutInterval><link>https://example.com/2</link></item></channel></rss>`
	if _, err := ParseAppcastItems([]byte(undated), driver.UpdateRequest{Phased: true, RolloutID: 6}, released); err != nil {
		t.Errorf("an undated phased item was held back: %v", err)
	}
}

func TestPubDate(t *testing.T) {
	want := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, date := range []string{"Tue, 01 Dec 2026 12:00:00 +0000", "Tue, 1 Dec 2026 13:00:00 +0100", " Tue, 01 Dec 2026 12:00:00 GMT ", "1 Dec 2026 12:00:00 +0000"} {
		if got, ok := pubDate(date); !ok || !got.Equal(want) {
			t.Errorf("pubDate(%q) = %v, %v; want %v", date, got, ok, want)
		}
	}
	if _, ok := pubDate("yesterday"); ok {
		t.Error("pubDate read yesterday")
	}
}

func TestChannelFeed(t *testing.T) {
	for _, c := range []struct{ feed, channel, want string }{
		{"https://example.com/appcast-windows_x64.xml", "", "https://example.com/appcast-windows_x64.xml"},
		{"https://example.com/appcast-windows_x64.xml", "beta", "https://example.com/appcast-windows_x64-beta.xml"},
		{"https://example.com/releases/latest/download/appcast-windows_arm64.xml?x=1", "rc", "https://example.com/releases/latest/download/appcast-windows_arm64-rc.xml?x=1"},
	} {
		if got := ChannelFeed(c.feed, c.channel); got != c.want {
			t.Errorf("ChannelFeed(%q, %q) = %q, want %q", c.feed, c.channel, got, c.want)
		}
	}
}

func TestRequestOf(t *testing.T) {
	if got := RequestOf(&driver.MountItem{}); got != (driver.UpdateRequest{}) {
		t.Errorf("RequestOf without Update = %+v", got)
	}
	r := driver.UpdateRequest{Channel: "beta", Phased: true, RolloutID: 9}
	if got := RequestOf(&driver.MountItem{Payload: &r}); got != r {
		t.Errorf("RequestOf = %+v, want %+v", got, r)
	}
}
