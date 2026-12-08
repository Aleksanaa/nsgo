package windows

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWebStoreFolder(t *testing.T) {
	base := filepath.Join("C:", "Users", "app", "WebView2")
	if got := webStoreFolder(base, ""); got != base {
		t.Fatalf("default folder = %q, want %q", got, base)
	}
	work := webStoreFolder(base, "work")
	personal := webStoreFolder(base, "personal")
	if work == base || work == personal {
		t.Fatalf("named folders collided: work=%q personal=%q", work, personal)
	}
	if !strings.HasPrefix(work, filepath.Join(base, "stores")+string(filepath.Separator)) {
		t.Fatalf("work folder = %q, want under stores/", work)
	}
}

func TestWebViewEnvironmentSpec(t *testing.T) {
	base := filepath.Join("tmp", "WebView2")

	// Default view uses base folder, no args, not in-private.
	folder, args, inPrivate, err := webViewEnvironmentSpec(base, &driver.WebConfig{})
	if err != nil || folder != base || args != "" || inPrivate {
		t.Fatalf("default spec = (%q, %q, %v, %v)", folder, args, inPrivate, err)
	}

	// Incognito without proxy uses base folder + in-private.
	folder, args, inPrivate, err = webViewEnvironmentSpec(base, &driver.WebConfig{Incognito: true})
	if err != nil || folder != base || args != "" || !inPrivate {
		t.Fatalf("incognito spec = (%q, %q, %v, %v)", folder, args, inPrivate, err)
	}

	// Named DataStore without proxy uses stores/<key> and not in-private.
	folder, args, inPrivate, err = webViewEnvironmentSpec(base, &driver.WebConfig{DataStore: "work"})
	if err != nil || folder != webStoreFolder(base, "work") || args != "" || inPrivate {
		t.Fatalf("named store spec = (%q, %q, %v, %v)", folder, args, inPrivate, err)
	}

	// Named DataStore with proxy uses the same stores/<key> folder with proxy args.
	folder, args, inPrivate, err = webViewEnvironmentSpec(base, &driver.WebConfig{
		DataStore: "work",
		Proxy:     driver.WebProxy{URL: "socks5://127.0.0.1:1080", Bypass: []string{"*.internal"}},
	})
	if err != nil || folder != webStoreFolder(base, "work") || inPrivate {
		t.Fatalf("named store+proxy spec = (%q, %q, %v, %v)", folder, args, inPrivate, err)
	}
	wantArgs := `--proxy-server=socks5://127.0.0.1:1080 --proxy-bypass-list="<-loopback>;*.internal"`
	if args != wantArgs {
		t.Fatalf("args = %q, want %q", args, wantArgs)
	}

	// Proxy without DataStore uses an ephemeral in-private proxy environment apart from base.
	folder, args, inPrivate, err = webViewEnvironmentSpec(base, &driver.WebConfig{
		Proxy: driver.WebProxy{URL: "http://127.0.0.1:8080"},
	})
	if err != nil || folder == base || !strings.Contains(folder, "proxy") || !inPrivate {
		t.Fatalf("default+proxy spec = (%q, %q, %v, %v)", folder, args, inPrivate, err)
	}
	if args != `--proxy-server=http://127.0.0.1:8080 --proxy-bypass-list="<-loopback>"` {
		t.Fatalf("args = %q", args)
	}

	// Incognito takes precedence over DataStore even with a proxy.
	folder, _, inPrivate, err = webViewEnvironmentSpec(base, &driver.WebConfig{
		Incognito: true,
		DataStore: "work",
		Proxy:     driver.WebProxy{URL: "http://127.0.0.1:8080"},
	})
	if err != nil || folder == webStoreFolder(base, "work") || !inPrivate {
		t.Fatalf("incognito+store+proxy spec = (%q, %v, %v)", folder, inPrivate, err)
	}

	// Invalid proxy returns an error.
	if _, _, _, err := webViewEnvironmentSpec(base, &driver.WebConfig{
		Proxy: driver.WebProxy{URL: "ftp://127.0.0.1:21"},
	}); err == nil {
		t.Fatal("invalid proxy succeeded, want error")
	}
}
