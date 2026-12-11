package android

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestFilterWebProxyRefusesProxiedViews(t *testing.T) {
	proxied := driver.WebConfig{
		Source: driver.WebSource{Src: "https://example.com/private"},
		Proxy:  driver.WebProxy{URL: "socks5://127.0.0.1:1080"},
	}
	direct := driver.WebConfig{
		Source: driver.WebSource{Src: "https://example.com/public"},
	}
	batch := &driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemWeb, ID: 10, Payload: &proxied},
		{Kind: driver.ItemWeb, ID: 11, Payload: &direct},
	}}

	var events []driver.Event
	out := filterWebProxy(batch, func(ev driver.Event) { events = append(events, ev) })

	if got := out.Items[0].Web(); got.Proxy.URL != "" || got.Source.Src != "about:blank" {
		t.Fatalf("proxied view after filter = %+v, want about:blank without proxy", got)
	}
	if out.Items[1].Web() != &direct {
		t.Fatal("direct view was unexpectedly copied or altered")
	}
	if batch.Items[0].Web().Proxy.URL != "socks5://127.0.0.1:1080" {
		t.Fatal("filterWebProxy mutated the input batch")
	}
	if len(events) != 1 || events[0].Kind != driver.EventError || events[0].ID != 10 {
		t.Fatalf("events = %+v, want one EventError for ID 10", events)
	}
	failure, ok := events[0].Data.(*driver.WebFailure)
	if !ok || !errors.Is(failure.Err, errors.ErrUnsupported) {
		t.Fatalf("EventError Data = %#v, want ErrUnsupported", events[0].Data)
	}
}

func TestFilterWebDataStoreRefusesNamedStores(t *testing.T) {
	named := driver.WebConfig{
		Source:    driver.WebSource{Src: "https://example.com/acct-a"},
		DataStore: "acct-a",
	}
	incog := driver.WebConfig{
		Source:    driver.WebSource{Src: "https://example.com/incog"},
		DataStore: "acct-a",
		Incognito: true,
	}
	shared := driver.WebConfig{
		Source: driver.WebSource{Src: "https://example.com/shared"},
	}
	batch := &driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemWeb, ID: 20, Payload: &named},
		{Kind: driver.ItemWeb, ID: 21, Payload: &incog},
		{Kind: driver.ItemWeb, ID: 22, Payload: &shared},
	}}

	var events []driver.Event
	out := filterWebDataStore(batch, func(ev driver.Event) { events = append(events, ev) })

	if got := out.Items[0].Web(); got.DataStore != "" || got.Source.Src != "about:blank" {
		t.Fatalf("named DataStore view after filter = %+v, want about:blank without DataStore", got)
	}
	if out.Items[1].Web() != &incog || out.Items[2].Web() != &shared {
		t.Fatal("incognito or shared view was unexpectedly copied or altered")
	}
	if batch.Items[0].Web().DataStore != "acct-a" {
		t.Fatal("filterWebDataStore mutated the input batch")
	}
	if len(events) != 1 || events[0].Kind != driver.EventError || events[0].ID != 20 || events[0].Text != driver.NoWebDataStore {
		t.Fatalf("events = %+v, want one EventError with NoWebDataStore for ID 20", events)
	}
	failure, ok := events[0].Data.(*driver.WebFailure)
	if !ok || !errors.Is(failure.Err, errors.ErrUnsupported) {
		t.Fatalf("EventError Data = %#v, want ErrUnsupported", events[0].Data)
	}
}
