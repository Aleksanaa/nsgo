//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestAndroidPurchaseRuntimeBridgeAndLegacyFallback(t *testing.T) {
	out, err := os.CreateTemp(t.TempDir(), "pipe")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()

	s := &surface{
		out:     out,
		started: make(chan struct{}),
		env:     driver.Environment{OS: driver.OSAndroid, PixelRatio: 2, TypeScale: 1, Purchases: true},
	}

	// Queue an early unsolicited transaction update BEFORE EnablePurchases() runs.
	earlyUpdate := []byte(`{"update":true,"transaction":{"id":"GPA.EARLY-1","productID":"com.example.pro.monthly","productType":"autoRenewable","purchaseDate":1733800000000,"quantity":1,"signed":"play-early-token","verified":true}}`)
	s.receivePurchaseReply(earlyUpdate)

	updateCh := make(chan core.Transaction, 2)
	buyResultCh := make(chan struct {
		tx  core.Transaction
		err error
	}, 2)
	var rootScope *core.Scope
	mounted := make(chan struct{}, 1)

	eng := engine.Start(s, func(cx *core.Scope) core.Node {
		rootScope = cx
		cx.OnPurchaseUpdate(func(tr core.Transaction) {
			updateCh <- tr
		})
		select {
		case mounted <- struct{}{}:
		default:
		}
		return core.View{}
	}, engine.Options{
		Size:        driver.Size{Width: 400, Height: 600},
		Environment: s.env,
	})
	s.engine = eng
	close(s.started)
	defer eng.Close()

	<-mounted

	// Early unsolicited update must drain into OnPurchaseUpdate once EnablePurchases ran.
	select {
	case got := <-updateCh:
		if got.ID != "GPA.EARLY-1" || got.Signed != "play-early-token" || !got.Verified {
			t.Fatalf("early update = %+v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for buffered early OnPurchaseUpdate")
	}

	// 1. Legacy runtime without purchasesCap: answers PurchasesUnavailable without writing extPurchase to the pipe.
	rootScope.Post(func() {
		rootScope.Purchase("com.example.pro.monthly", core.PurchaseOptions{}, func(tr core.Transaction, err error) {
			buyResultCh <- struct {
				tx  core.Transaction
				err error
			}{tr, err}
		})
	})
	select {
	case res := <-buyResultCh:
		if !errors.Is(res.err, core.PurchasesUnavailable) {
			t.Fatalf("legacy purchase err = %v, want PurchasesUnavailable", res.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for legacy PurchasesUnavailable")
	}
	if _, err := out.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(out)
	for {
		kind, payload, err := readMessage(r)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("readMessage: %v", err)
		}
		if kind == msgExtended && len(payload) > 0 && payload[0] == extPurchase {
			t.Fatalf("legacy runtime must not write extPurchase frame, got %q", payload[1:])
		}
	}

	// 2. Modern embedded runtime with extendedMessages + purchasesCap: writes extPurchase and resolves Purchase callback.
	pos, err := out.Seek(0, io.SeekEnd)
	if err != nil {
		t.Fatal(err)
	}
	s.extendedMessages.Store(true)
	s.purchasesCap.Store(true)

	const accountUUID = "123e4567-e89b-12d3-a456-426614174000"
	rootScope.Post(func() {
		rootScope.Purchase("com.example.pro.monthly", core.PurchaseOptions{AccountToken: accountUUID}, func(tr core.Transaction, err error) {
			buyResultCh <- struct {
				tx  core.Transaction
				err error
			}{tr, err}
		})
	})
	eng.Sync()

	if _, err := out.Seek(pos, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	r = bufio.NewReader(out)
	var wire purchaseWireRequest
	found := false
	for {
		kind, payload, err := readMessage(r)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("readMessage: %v", err)
		}
		if kind == msgExtended && len(payload) > 1 && payload[0] == extPurchase {
			if err := json.Unmarshal(payload[1:], &wire); err != nil {
				t.Fatalf("unmarshal extPurchase: %v", err)
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected extPurchase frame on wire")
	}
	if wire.Command != "buy" || wire.Product != "com.example.pro.monthly" || wire.AccountToken != accountUUID {
		t.Fatalf("unexpected extPurchase wire request: %+v", wire)
	}

	// Feed Java's PURCHASE_REPLY back into Go.
	replyJSON, err := json.Marshal(purchaseWireReply{
		Surface: wire.Surface,
		Count:   wire.Count,
		Transaction: &purchaseWireTransaction{
			ID:           "GPA.LIVE-1",
			ProductID:    wire.Product,
			ProductType:  string(driver.ProductAutoRenewable),
			PurchaseDate: 1733800000000,
			Quantity:     1,
			AccountToken: accountUUID,
			Environment:  "Production",
			Signed:       "play-live-purchase-token",
			Verified:     true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.receivePurchaseReply(replyJSON)

	select {
	case res := <-buyResultCh:
		if res.err != nil {
			t.Fatalf("modern purchase err = %v", res.err)
		}
		if res.tx.ID != "GPA.LIVE-1" || res.tx.Signed != "play-live-purchase-token" || res.tx.AccountToken != accountUUID || !res.tx.Verified {
			t.Fatalf("modern purchase tx = %+v", res.tx)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for Purchase callback")
	}
}
