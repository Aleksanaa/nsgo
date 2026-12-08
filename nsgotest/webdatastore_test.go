package nsgotest

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestWebConfigReportsDataStoreAndProxyAndSimulatesNamedStores(t *testing.T) {
	if Target() != "" {
		t.Skip("inspects the headless WebConfig snapshot and simulated named stores")
	}
	var scope *core.Scope
	app := Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{Children: []core.Node{
			core.WebView{
				TestID:    "work",
				Source:    core.WebSrc("https://example.com"),
				DataStore: "work",
				Proxy:     core.WebProxy{URL: "socks5://127.0.0.1:1080", Bypass: []string{"localhost"}},
				Style:     core.Style{Width: core.Pt(100), Height: core.Pt(100)},
			},
			core.WebView{
				TestID: "default",
				Source: core.WebSrc("https://example.com"),
				Style:  core.Style{Width: core.Pt(100), Height: core.Pt(100)},
			},
		}}
	})

	work := app.Find("id:work").Web
	if work.DataStore != "work" || work.Proxy.URL != "socks5://127.0.0.1:1080" || !slices.Equal(work.Proxy.Bypass, []string{"localhost"}) {
		t.Fatalf("work WebConfig = %+v", work)
	}
	def := app.Find("id:default").Web
	if def.DataStore != "" || def.Proxy.URL != "" {
		t.Fatalf("default WebConfig = %+v", def)
	}

	// Set cookies in default, work and personal stores and verify isolation.
	app.Post(func() {
		scope.SetWebCookies([]core.WebCookie{{Name: "def", Value: "0", Domain: "example.com"}}, nil)
		scope.SetWebCookiesIn("work", []core.WebCookie{{Name: "w", Value: "1", Domain: "example.com"}}, nil)
		scope.SetWebCookiesIn("personal", []core.WebCookie{{Name: "p", Value: "2", Domain: "example.com"}}, nil)
	})
	app.Settle()

	var defList, workList, personalList []core.WebCookie
	app.Post(func() {
		scope.WebCookies(core.WebCookieFilter{}, func(c []core.WebCookie, err error) {
			if err != nil {
				t.Fatalf("default WebCookies: %v", err)
			}
			defList = c
		})
		scope.WebCookies(core.WebCookieFilter{DataStore: "work"}, func(c []core.WebCookie, err error) {
			if err != nil {
				t.Fatalf("work WebCookies: %v", err)
			}
			workList = c
		})
		scope.WebCookies(core.WebCookieFilter{DataStore: "personal"}, func(c []core.WebCookie, err error) {
			if err != nil {
				t.Fatalf("personal WebCookies: %v", err)
			}
			personalList = c
		})
	})
	app.Settle()

	if len(defList) != 1 || defList[0].Name != "def" {
		t.Fatalf("default cookies = %+v", defList)
	}
	if len(workList) != 1 || workList[0].Name != "w" {
		t.Fatalf("work cookies = %+v", workList)
	}
	if len(personalList) != 1 || personalList[0].Name != "p" {
		t.Fatalf("personal cookies = %+v", personalList)
	}

	// Clearing work leaves personal and default intact.
	app.Post(func() {
		scope.ClearWebsiteDataIn("work", nil)
	})
	app.Settle()
	if len(app.WebDataStores["work"]) != 0 {
		t.Fatalf("work still has cookies after clear: %+v", app.WebDataStores["work"])
	}
	if len(app.WebDataStores["personal"]) != 1 || len(app.WebCookies) != 1 {
		t.Fatalf("clear of work affected other stores: personal=%+v default=%+v", app.WebDataStores["personal"], app.WebCookies)
	}

	// Deleting personal removes it and records the deletion.
	app.Post(func() {
		scope.DeleteWebsiteDataStore("personal", nil)
	})
	app.Settle()
	if _, exists := app.WebDataStores["personal"]; exists {
		t.Fatal("personal store still exists after delete")
	}
	if !slices.Equal(app.DeletedWebDataStores, []string{"personal"}) {
		t.Fatalf("DeletedWebDataStores = %v, want [personal]", app.DeletedWebDataStores)
	}
}
