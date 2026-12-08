//go:build darwin

package apple

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var webProxyAPI struct {
	once         sync.Once
	available    bool
	endpointHost func(host, port string) objc.ID
	httpConnect  func(endpoint, tlsOptions objc.ID) objc.ID
	socksv5      func(endpoint objc.ID) objc.ID
	tlsOptions   func() objc.ID
	setAuth      func(cfg objc.ID, user, pass string)
	addExcluded  func(cfg objc.ID, domain string)
	release      func(objc.ID)
}

func bindWebProxyAPI() bool {
	webProxyAPI.once.Do(func() {
		webProxyAPI.available = loadWebProxyAPI()
	})
	return webProxyAPI.available
}

func loadWebProxyAPI() bool {
	lib, err := purego.Dlopen("/System/Library/Frameworks/Network.framework/Network", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return false
	}
	for name, into := range map[string]any{
		"nw_endpoint_create_host":                   &webProxyAPI.endpointHost,
		"nw_proxy_config_create_http_connect":       &webProxyAPI.httpConnect,
		"nw_proxy_config_create_socksv5":            &webProxyAPI.socksv5,
		"nw_tls_create_options":                     &webProxyAPI.tlsOptions,
		"nw_proxy_config_set_username_and_password": &webProxyAPI.setAuth,
		"nw_proxy_config_add_excluded_domain":       &webProxyAPI.addExcluded,
		"nw_release":                                &webProxyAPI.release,
	} {
		sym, err := purego.Dlsym(lib, name)
		if err != nil {
			purego.Dlclose(lib)
			return false
		}
		purego.RegisterFunc(into, sym)
	}
	return true
}

// nsUUID returns a retained NSUUID parsed from s, or 0 if invalid.
func nsUUID(s string) objc.ID {
	return objc.ID(Class("NSUUID")).Send(sel("alloc")).Send(sel("initWithUUIDString:"), NSString(s))
}

// webDataStoreForName returns the WKWebsiteDataStore for name (the default store when empty, or the named persistent store on macOS 14+ / iOS 17+). Returns (0, false) when a named store is requested on an OS without dataStoreForIdentifier:.
func webDataStoreForName(name string) (objc.ID, bool) {
	cls := objc.ID(Class("WKWebsiteDataStore"))
	if name == "" {
		return cls.Send(sel("defaultDataStore")), true
	}
	if !responds(cls, "dataStoreForIdentifier:") {
		return 0, false
	}
	uuid := nsUUID(driver.WebDataStoreUUID(name))
	if uuid == 0 {
		return 0, false
	}
	defer uuid.Send(sel("release"))
	store := cls.Send(sel("dataStoreForIdentifier:"), uuid)
	return store, store != 0
}

// applyWebProxy configures store's proxyConfigurations from p on macOS 14+ / iOS 17+.
// When p.URL is empty it clears any proxy configurations previously attached to store.
func applyWebProxy(store objc.ID, p driver.WebProxy) error {
	if p.URL == "" {
		if store != 0 && responds(store, "setProxyConfigurations:") {
			store.Send(sel("setProxyConfigurations:"), objc.ID(0))
		}
		return nil
	}
	parsed, err := driver.ParseWebProxy(p)
	if err != nil {
		return err
	}
	if store == 0 || !responds(store, "setProxyConfigurations:") || !bindWebProxyAPI() {
		return fmt.Errorf("nsgo: web view proxies require macOS 14 or iOS 17 or later: %w", errors.ErrUnsupported)
	}
	endpoint := webProxyAPI.endpointHost(parsed.Host, parsed.Port)
	if endpoint == 0 {
		return fmt.Errorf("nsgo: could not create proxy endpoint for %s:%s", parsed.Host, parsed.Port)
	}
	defer webProxyAPI.release(endpoint)

	var cfg objc.ID
	switch parsed.Scheme {
	case "http":
		cfg = webProxyAPI.httpConnect(endpoint, 0)
	case "https":
		tls := webProxyAPI.tlsOptions()
		if tls == 0 {
			return errors.New("nsgo: could not create TLS options for HTTPS proxy")
		}
		cfg = webProxyAPI.httpConnect(endpoint, tls)
		webProxyAPI.release(tls)
	case "socks5":
		cfg = webProxyAPI.socksv5(endpoint)
	default:
		return fmt.Errorf("nsgo: unsupported web view proxy scheme %q", parsed.Scheme)
	}
	if cfg == 0 {
		return fmt.Errorf("nsgo: could not create proxy configuration for %s", parsed.ServerURL())
	}
	defer webProxyAPI.release(cfg)

	if parsed.HasAuth {
		webProxyAPI.setAuth(cfg, parsed.Username, parsed.Password)
	}
	for _, entry := range parsed.Bypass {
		if domain := appleProxyExcludedDomain(entry); domain != "" {
			webProxyAPI.addExcluded(cfg, domain)
		}
	}
	arr := objc.ID(Class("NSArray")).Send(sel("arrayWithObject:"), cfg)
	store.Send(sel("setProxyConfigurations:"), arr)
	return nil
}

// appleProxyExcludedDomain converts a bypass rule (such as "*.internal" or "localhost")
// into the domain suffix form nw_proxy_config_add_excluded_domain expects.
func appleProxyExcludedDomain(entry string) string {
	s := strings.TrimSpace(entry)
	if s == "" || s == "*" {
		return ""
	}
	if strings.HasPrefix(s, "*.") {
		return s[1:] // ".internal"
	}
	return s
}
