package windows

import (
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webStoreFolder returns the WebView2 user data folder for dataStore under base:
// base itself for the app's default store, or base/stores/<key> for a named store.
func webStoreFolder(base, dataStore string) string {
	if dataStore == "" {
		return base
	}
	return filepath.Join(base, "stores", driver.WebDataStoreKey(dataStore))
}

// webViewEnvironmentSpec resolves the WebView2 user data folder, additional browser
// arguments and whether the controller uses in-private mode for config c under base.
func webViewEnvironmentSpec(base string, c *driver.WebConfig) (folder, args string, inPrivate bool, err error) {
	inPrivate = c.Incognito
	if c.Proxy.URL == "" {
		if inPrivate {
			return base, "", true, nil
		}
		return webStoreFolder(base, c.DataStore), "", false, nil
	}
	parsed, err := driver.ParseWebProxy(c.Proxy)
	if err != nil {
		return "", "", false, err
	}
	args = webProxyBrowserArgs(parsed)
	if inPrivate || c.DataStore == "" {
		return filepath.Join(base, "proxy", driver.WebProxyKey(parsed)), args, true, nil
	}
	return webStoreFolder(base, c.DataStore), args, false, nil
}

// webProxyBrowserArgs builds Chromium AdditionalBrowserArguments for p.
// It places <-loopback> ahead of any explicit bypass rules so localhost and
// 127.0.0.1 route through the proxy unless the app explicitly bypasses them.
func webProxyBrowserArgs(p driver.ParsedWebProxy) string {
	if p.Scheme == "" {
		return ""
	}
	bypass := make([]string, 0, 1+len(p.Bypass))
	bypass = append(bypass, "<-loopback>")
	bypass = append(bypass, p.Bypass...)
	return "--proxy-server=" + p.ServerURL() + ` --proxy-bypass-list="` + strings.Join(bypass, ";") + `"`
}
