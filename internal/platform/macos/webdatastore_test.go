//go:build darwin && !ios

package macos

import (
	"bufio"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebViewNamedDataStoresIsolatePersistClearAndDelete verifies that two web views with different DataStore names keep separate cookies and localStorage, survive an app restart, leave the default shared store unaffected, and can be cleared (ClearWebsiteDataIn) and deleted (DeleteWebsiteDataStore) independently.
func TestWebViewNamedDataStoresIsolatePersistClearAndDelete(t *testing.T) {
	if phase := os.Getenv("NSGO_TEST_DATASTORE_PROCESS"); phase != "" {
		dataStoreApp(t, phase)
		return
	}

	var mu sync.Mutex
	heard := map[string]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		profile := r.URL.Query().Get("profile")
		val := r.URL.Query().Get("val")
		key := r.URL.Path + ":" + profile
		mu.Lock()
		heard[key] = r.Header.Get("Cookie")
		mu.Unlock()
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/set" {
			w.Header().Set("Set-Cookie", "prof="+val+"; HttpOnly; Path=/; Max-Age=120")
			fmt.Fprintf(w, `<!doctype html><script>localStorage.setItem('prof', %q); window.nsgo.postMessage('set:' + %q + ':' + localStorage.getItem('prof'));</script>`, val, profile)
			return
		}
		fmt.Fprintf(w, `<!doctype html><script>window.nsgo.postMessage('check:' + %q + ':' + localStorage.getItem('prof'));</script>`, profile)
	}))
	defer server.Close()

	runID := rand.Text()
	workStore := "nsgo-test-work-" + runID
	personalStore := "nsgo-test-personal-" + runID
	workVal := "W-" + rand.Text()
	personalVal := "P-" + rand.Text()
	defaultVal := "D-" + rand.Text()

	run := func(phase string) string {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(),
			"NSGO_TEST_DATASTORE_PROCESS="+phase,
			"NSGO_TEST_SERVER="+server.URL,
			"NSGO_TEST_WORK_STORE="+workStore,
			"NSGO_TEST_PERSONAL_STORE="+personalStore,
			"NSGO_TEST_WORK_VAL="+workVal,
			"NSGO_TEST_PERSONAL_VAL="+personalVal,
			"NSGO_TEST_DEFAULT_VAL="+defaultVal,
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", phase, err, out)
		}
		return string(out)
	}

	run("set")
	persistOut := run("persist")

	mu.Lock()
	workCookie := heard["/check:work"]
	personalCookie := heard["/check:personal"]
	defaultCookie := heard["/check:default"]
	afterClearCookie := heard["/afterclear:work"]
	mu.Unlock()

	if !strings.Contains(workCookie, "prof="+workVal) {
		t.Errorf("after restart work sent Cookie %q, want prof=%s", workCookie, workVal)
	}
	if strings.Contains(workCookie, personalVal) || strings.Contains(workCookie, defaultVal) {
		t.Errorf("work leaked another store's cookie: %q", workCookie)
	}
	if !strings.Contains(personalCookie, "prof="+personalVal) {
		t.Errorf("after restart personal sent Cookie %q, want prof=%s", personalCookie, personalVal)
	}
	if strings.Contains(personalCookie, workVal) || strings.Contains(personalCookie, defaultVal) {
		t.Errorf("personal leaked another store's cookie: %q", personalCookie)
	}
	if !strings.Contains(defaultCookie, "prof="+defaultVal) {
		t.Errorf("after restart default sent Cookie %q, want prof=%s", defaultCookie, defaultVal)
	}
	if !strings.Contains(persistOut, "check:work:"+workVal) {
		t.Errorf("after restart work did not keep its localStorage:\n%s", persistOut)
	}
	if !strings.Contains(persistOut, "check:personal:"+personalVal) {
		t.Errorf("after restart personal did not keep its localStorage:\n%s", persistOut)
	}
	if !strings.Contains(persistOut, "check:default:"+defaultVal) {
		t.Errorf("after restart default did not keep its localStorage:\n%s", persistOut)
	}
	if strings.Contains(afterClearCookie, workVal) {
		t.Errorf("after ClearWebsiteDataIn(work) view still sent Cookie %q", afterClearCookie)
	}
	if !strings.Contains(persistOut, "check:work-cleared:null") {
		t.Errorf("after ClearWebsiteDataIn(work) localStorage was not cleared:\n%s", persistOut)
	}

	deletedOut := run("deleted")
	mu.Lock()
	afterDeleteCookie := heard["/afterdelete:personal"]
	mu.Unlock()
	if strings.Contains(afterDeleteCookie, personalVal) {
		t.Errorf("after DeleteWebsiteDataStore(personal) view still sent Cookie %q", afterDeleteCookie)
	}
	if !strings.Contains(deletedOut, "check:personal-deleted:null") {
		t.Errorf("after DeleteWebsiteDataStore(personal) localStorage was not removed:\n%s", deletedOut)
	}
}

func dataStoreApp(t *testing.T, phase string) {
	server := os.Getenv("NSGO_TEST_SERVER")
	workStore := os.Getenv("NSGO_TEST_WORK_STORE")
	personalStore := os.Getenv("NSGO_TEST_PERSONAL_STORE")
	workVal := os.Getenv("NSGO_TEST_WORK_VAL")
	personalVal := os.Getenv("NSGO_TEST_PERSONAL_VAL")
	defaultVal := os.Getenv("NSGO_TEST_DEFAULT_VAL")

	app := func(cx *core.Scope) core.Node {
		stage := core.NewSignal(cx, phase)
		size := core.Style{Width: core.Pt(120), Height: core.Pt(100)}

		seen := map[string]bool{}
		onMsg := func(m string) {
			t.Logf("%s", m)
			switch stage.Get() {
			case "set":
				seen[m] = true
				if len(seen) < 3 {
					return
				}
				// Verify SetWebCookiesIn + WebCookies isolation between stores.
				cx.SetWebCookiesIn(workStore, []core.WebCookie{
					{Name: "extra", Value: workVal, Domain: "work.test", Path: "/", Expires: time.Now().Add(time.Hour)},
				}, func(err error) {
					if err != nil {
						t.Errorf("SetWebCookiesIn(work): %v", err)
						cx.Quit()
						return
					}
					cx.WebCookies(core.WebCookieFilter{DataStore: workStore, Domain: "work.test"}, func(cookies []core.WebCookie, err error) {
						if err != nil || len(cookies) != 1 || cookies[0].Value != workVal {
							t.Errorf("WebCookies(work, work.test) = (%+v, %v)", cookies, err)
						}
						cx.WebCookies(core.WebCookieFilter{DataStore: personalStore, Domain: "work.test"}, func(cookies []core.WebCookie, err error) {
							if err != nil || len(cookies) != 0 {
								t.Errorf("WebCookies(personal, work.test) = (%+v, %v), want empty", cookies, err)
							}
							cx.WebCookies(core.WebCookieFilter{Domain: "work.test"}, func(cookies []core.WebCookie, err error) {
								if err != nil || len(cookies) != 0 {
									t.Errorf("default WebCookies(work.test) = (%+v, %v), want empty", cookies, err)
								}
								cx.Quit()
							})
						})
					})
				})

			case "persist":
				seen[m] = true
				if len(seen) < 3 {
					return
				}
				// Unmount views, clear work, verify personal is untouched, then reload work.
				stage.Set("clearing")
				cx.ClearWebsiteDataIn(workStore, func(err error) {
					if err != nil {
						t.Errorf("ClearWebsiteDataIn(work): %v", err)
						cx.Quit()
						return
					}
					cx.WebCookies(core.WebCookieFilter{DataStore: workStore}, func(cookies []core.WebCookie, err error) {
						if err != nil || len(cookies) != 0 {
							t.Errorf("after ClearWebsiteDataIn(work) cookies = (%+v, %v), want empty", cookies, err)
						}
						cx.WebCookies(core.WebCookieFilter{DataStore: personalStore, URL: server + "/check"}, func(cookies []core.WebCookie, err error) {
							if err != nil || !slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "prof" && c.Value == personalVal }) {
								t.Errorf("clearing work affected personal cookies: (%+v, %v)", cookies, err)
							}
							stage.Set("afterclear")
						})
					})
				})

			case "afterclear":
				// Unmount view before removing both named stores from disk.
				stage.Set("deleting")
				// Let unmount commit before removeDataStoreForIdentifier:.
				cx.Post(func() {
					cx.DeleteWebsiteDataStore(personalStore, func(err error) {
						if err != nil {
							t.Errorf("DeleteWebsiteDataStore(personal): %v", err)
						}
						cx.DeleteWebsiteDataStore(workStore, func(err error) {
							if err != nil {
								t.Errorf("DeleteWebsiteDataStore(work): %v", err)
							}
							cx.Quit()
						})
					})
				})

			case "deleted":
				stage.Set("cleanup")
				cx.Post(func() {
					cx.DeleteWebsiteDataStore(personalStore, func(err error) {
						if err != nil {
							t.Errorf("cleanup DeleteWebsiteDataStore(personal): %v", err)
						}
						cx.Quit()
					})
				})
			}
		}

		return core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				switch stage.Get() {
				case "set":
					return core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
						core.WebView{Source: core.WebSrc(server + "/set?profile=work&val=" + workVal), DataStore: workStore, Style: size, OnMessage: onMsg},
						core.WebView{Source: core.WebSrc(server + "/set?profile=personal&val=" + personalVal), DataStore: personalStore, Style: size, OnMessage: onMsg},
						core.WebView{Source: core.WebSrc(server + "/set?profile=default&val=" + defaultVal), Style: size, OnMessage: onMsg},
					}}
				case "persist":
					return core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
						core.WebView{Source: core.WebSrc(server + "/check?profile=work"), DataStore: workStore, Style: size, OnMessage: onMsg},
						core.WebView{Source: core.WebSrc(server + "/check?profile=personal"), DataStore: personalStore, Style: size, OnMessage: onMsg},
						core.WebView{Source: core.WebSrc(server + "/check?profile=default"), Style: size, OnMessage: onMsg},
					}}
				case "afterclear":
					return core.WebView{Source: core.WebSrc(server + "/afterclear?profile=work-cleared"), DataStore: workStore, Style: size, OnMessage: onMsg}
				case "deleted":
					return core.WebView{Source: core.WebSrc(server + "/afterdelete?profile=personal-deleted"), DataStore: personalStore, Style: size, OnMessage: onMsg}
				default:
					return core.View{}
				}
			}),
		}}
	}

	watchdog := time.AfterFunc(45*time.Second, func() { panic("dataStoreApp timed out in phase " + phase) })
	defer watchdog.Stop()
	onMain(func() { Run(app, Options{Title: "Web DataStore", Width: 400, Height: 120}) })
}

// TestWebViewProxyRoutesThroughHTTPAndSOCKS5 verifies that a WebView with an HTTP or SOCKS5 Proxy loads through the proxy while a view without a Proxy (and one whose Bypass list matches the host) connects directly.
func TestWebViewProxyRoutesThroughHTTPAndSOCKS5(t *testing.T) {
	if os.Getenv("NSGO_TEST_PROXY_PROCESS") != "" {
		proxyApp(t)
		return
	}

	var mu sync.Mutex
	directPaths := map[string]int{}
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		directPaths[r.URL.Path]++
		mu.Unlock()
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!doctype html><script>window.nsgo.postMessage('loaded:' + %q);</script>`, r.URL.Path)
	}))
	defer target.Close()

	targetAddr := strings.TrimPrefix(target.URL, "http://")
	httpProxyAddr, httpProxyHits, closeHTTPProxy := startTestHTTPProxy(t, targetAddr)
	defer closeHTTPProxy()

	socksProxyAddr, socksProxyHits, closeSOCKSProxy := startTestSOCKS5Proxy(t, targetAddr)
	defer closeSOCKSProxy()

	socksStore := "nsgo-test-socks-" + rand.Text()
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(),
		"NSGO_TEST_PROXY_PROCESS=1",
		"NSGO_TEST_TARGET="+target.URL,
		"NSGO_TEST_HTTP_PROXY="+httpProxyAddr,
		"NSGO_TEST_SOCKS_PROXY="+socksProxyAddr,
		"NSGO_TEST_SOCKS_STORE="+socksStore,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("proxyApp failed: %v\n%s", err, out)
	}
	text := string(out)
	for _, want := range []string{"loaded:/via-http", "loaded:/via-socks", "loaded:/direct", "bypass-failed"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in output:\n%s", want, text)
		}
	}
	if n := httpProxyHits.Load(); n != 1 {
		t.Errorf("HTTP proxy handled %d connections, want 1 (direct and bypass views must not use it)\n%s", n, text)
	}
	if n := socksProxyHits.Load(); n != 1 {
		t.Errorf("SOCKS5 proxy handled %d connections, want 1\n%s", n, text)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range []string{"/via-http", "/via-socks", "/direct"} {
		if directPaths[p] == 0 {
			t.Errorf("target server never received %s", p)
		}
	}
	if directPaths["/bypass"] != 0 {
		t.Errorf("target server received /bypass %d times, want 0 (bypassed host must not use proxy)", directPaths["/bypass"])
	}
}

func proxyApp(t *testing.T) {
	target := os.Getenv("NSGO_TEST_TARGET")
	httpProxy := os.Getenv("NSGO_TEST_HTTP_PROXY")
	socksProxy := os.Getenv("NSGO_TEST_SOCKS_PROXY")
	socksStore := os.Getenv("NSGO_TEST_SOCKS_STORE")

	app := func(cx *core.Scope) core.Node {
		alive := core.NewSignal(cx, true)
		seen := map[string]bool{}
		doneOne := func(m string) {
			t.Logf("%s", m)
			seen[m] = true
			if len(seen) == 4 {
				alive.Set(false)
				cx.Post(func() {
					cx.DeleteWebsiteDataStore(socksStore, func(err error) {
						if err != nil {
							t.Errorf("DeleteWebsiteDataStore(socks): %v", err)
						}
						cx.Quit()
					})
				})
			}
		}
		onErr := func(label string) func(error) {
			return func(err error) {
				t.Errorf("%s view error: %v", label, err)
			}
		}
		size := core.Style{Width: core.Pt(100), Height: core.Pt(100)}
		return core.Show{When: alive.Get, Then: func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
				core.WebView{
					Source:    core.WebSrc("http://proxy-target.test/via-http"),
					Proxy:     core.WebProxy{URL: "http://" + httpProxy},
					Style:     size,
					OnMessage: doneOne,
					OnError:   onErr("http"),
				},
				core.WebView{
					Source:    core.WebSrc("http://proxy-target.test/via-socks"),
					DataStore: socksStore,
					Proxy:     core.WebProxy{URL: "socks5://" + socksProxy},
					Style:     size,
					OnMessage: doneOne,
					OnError:   onErr("socks"),
				},
				core.WebView{
					Source:    core.WebSrc(target + "/direct"),
					Style:     size,
					OnMessage: doneOne,
					OnError:   onErr("direct"),
				},
				// proxy-target.test does not resolve in DNS, so bypassing the proxy must fail directly without hitting httpProxy.
				core.WebView{
					Source:    core.WebSrc("http://proxy-target.test/bypass"),
					Proxy:     core.WebProxy{URL: "http://" + httpProxy, Bypass: []string{"proxy-target.test"}},
					Style:     size,
					OnMessage: func(m string) { t.Errorf("bypass view unexpectedly loaded: %s", m) },
					OnError:   func(error) { doneOne("bypass-failed") },
				},
			}}
		}}
	}

	watchdog := time.AfterFunc(45*time.Second, func() { panic("proxyApp timed out") })
	defer watchdog.Stop()
	onMain(func() { Run(app, Options{Title: "Web Proxy", Width: 420, Height: 120}) })
}

// startTestHTTPProxy starts a local HTTP/1.1 proxy supporting both CONNECT tunneling and plain HTTP requests, routing proxy-target.test to targetAddr.
func startTestHTTPProxy(t *testing.T, targetAddr string) (addr string, hits *atomic.Int32, stop func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen HTTP proxy: %v", err)
	}
	hits = &atomic.Int32{}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go handleHTTPProxyConn(conn, targetAddr, hits)
		}
	}()
	return ln.Addr().String(), hits, func() { _ = ln.Close() }
}

func handleHTTPProxyConn(client net.Conn, targetAddr string, hits *atomic.Int32) {
	defer client.Close()
	br := bufio.NewReader(client)
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	hits.Add(1)
	dialAddr := req.Host
	if strings.HasPrefix(dialAddr, "proxy-target.test") {
		dialAddr = targetAddr
	}
	if req.Method == http.MethodConnect {
		upstream, err := net.DialTimeout("tcp", dialAddr, 5*time.Second)
		if err != nil {
			_, _ = io.WriteString(client, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
			return
		}
		defer upstream.Close()
		_, _ = io.WriteString(client, "HTTP/1.1 200 Connection Established\r\n\r\n")
		relay(client, br, upstream)
		return
	}
	// Plain HTTP proxy request.
	req.RequestURI = ""
	if strings.HasPrefix(req.URL.Host, "proxy-target.test") {
		req.URL.Host = targetAddr
		req.Host = targetAddr
	}
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		_, _ = io.WriteString(client, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
		return
	}
	defer resp.Body.Close()
	_ = resp.Write(client)
}

// startTestSOCKS5Proxy starts a minimal RFC 1928 SOCKS5 proxy supporting no-auth CONNECT, routing proxy-target.test to targetAddr.
func startTestSOCKS5Proxy(t *testing.T, targetAddr string) (addr string, hits *atomic.Int32, stop func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen SOCKS5 proxy: %v", err)
	}
	hits = &atomic.Int32{}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go handleSOCKS5Conn(conn, targetAddr, hits)
		}
	}()
	return ln.Addr().String(), hits, func() { _ = ln.Close() }
}

func handleSOCKS5Conn(client net.Conn, targetAddr string, hits *atomic.Int32) {
	defer client.Close()
	br := bufio.NewReader(client)
	// Greeting: VER, NMETHODS, METHODS...
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(br, hdr); err != nil || hdr[0] != 5 {
		return
	}
	methods := make([]byte, hdr[1])
	if _, err := io.ReadFull(br, methods); err != nil {
		return
	}
	// Select NO AUTHENTICATION REQUIRED (0x00).
	if _, err := client.Write([]byte{5, 0}); err != nil {
		return
	}
	// Request: VER, CMD, RSV, ATYP
	req := make([]byte, 4)
	if _, err := io.ReadFull(br, req); err != nil || req[0] != 5 || req[1] != 1 {
		return
	}
	var host string
	switch req[3] {
	case 1: // IPv4
		ip := make([]byte, 4)
		if _, err := io.ReadFull(br, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	case 3: // Domain
		n, err := br.ReadByte()
		if err != nil {
			return
		}
		dom := make([]byte, n)
		if _, err := io.ReadFull(br, dom); err != nil {
			return
		}
		host = string(dom)
	case 4: // IPv6
		ip := make([]byte, 16)
		if _, err := io.ReadFull(br, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	default:
		return
	}
	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(br, portBuf); err != nil {
		return
	}
	port := strconv.Itoa(int(binary.BigEndian.Uint16(portBuf)))
	target := net.JoinHostPort(host, port)
	if host == "proxy-target.test" {
		target = targetAddr
	}
	hits.Add(1)

	upstream, err := net.DialTimeout("tcp", target, 5*time.Second)
	if err != nil {
		_, _ = client.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	defer upstream.Close()
	if _, err := client.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0}); err != nil {
		return
	}
	relay(client, br, upstream)
}

func relay(client net.Conn, clientReader io.Reader, upstream net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(upstream, clientReader)
		if tc, ok := upstream.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(client, upstream)
		if tc, ok := client.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	wg.Wait()
}
