package android

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestPurchasesCapabilityAndProtocol(t *testing.T) {
	if capPurchases == 0 || capPurchases&(capPurchases-1) != 0 {
		t.Fatalf("capPurchases %d is not a single bit", capPurchases)
	}
	if capPurchases&(capCompressedETC2|capCompressedASTC|capWideColor|capScrollTarget|capImageStill|capDeviceCredential) != 0 {
		t.Fatalf("capPurchases %d collides with existing sixth capability bits", capPurchases)
	}
	for _, tc := range []struct {
		third, sixth byte
		want         bool
	}{
		{0, 0, false},
		{0, capPurchases, false},
		{capExtendedMessages, 0, false},
		{capExtendedMessages, capPurchases, true},
		{capExtendedMessages, capDeviceCredential | capPurchases, true},
	} {
		if got := purchasesSupported(tc.third, tc.sixth); got != tc.want {
			t.Errorf("third=%d sixth=%d: purchasesSupported = %v, want %v", tc.third, tc.sixth, got, tc.want)
		}
	}

	testhost.RequireSource(t)
	protocol, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{
		"CAP_PURCHASES":  capPurchases,
		"EXT_PURCHASE":   22,
		"PURCHASE_REPLY": 49,
	} {
		m := regexp.MustCompile(`static final int ` + name + ` = (\d+);`).FindSubmatch(protocol)
		if m == nil || string(m[1]) != strconv.Itoa(want) {
			t.Errorf("Protocol.java %s = %q, want %d", name, m, want)
		}
	}

	view, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	viewSrc := string(view)
	for _, want := range []string{
		"Protocol.CAP_PURCHASES",
		"case Protocol.EXT_PURCHASE:",
		"Purchases.handle(",
		"public void setBillingBridge(NsgoBillingBridge bridge)",
		"public void onBillingBridgeChanged()",
	} {
		if !strings.Contains(viewSrc, want) {
			t.Errorf("NsgoView.java missing expected purchases wiring %q", want)
		}
	}

	engine, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoEngine.java"))
	if err != nil {
		t.Fatal(err)
	}
	engineSrc := string(engine)
	for _, want := range []string{
		"public void setBillingBridge(NsgoBillingBridge bridge)",
		"public NsgoBillingBridge getBillingBridge()",
		"Protocol.PURCHASE_REPLY",
	} {
		if !strings.Contains(engineSrc, want) {
			t.Errorf("NsgoEngine.java missing expected purchases wiring %q", want)
		}
	}

	// Ensure NSGo's Java runtime stays 100% free of Google Play Billing imports.
	for _, name := range []string{"NsgoBillingBridge.java", "Purchases.java", "NsgoEngine.java", "NsgoView.java", "Protocol.java"} {
		src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(src), "import com.android.billingclient") {
			t.Errorf("%s must not import com.android.billingclient", name)
		}
	}
}

func TestReadEnvironmentPurchasesCapability(t *testing.T) {
	buildEnvPayload := func(third byte, includeSixth bool, sixth byte) []byte {
		var w writer
		w.points(0) // safeArea top, right, bottom, left
		w.points(0)
		w.points(0)
		w.points(0)
		w.points(0) // keyboardHeight
		w.float(1)  // fontScale
		w.float(2)  // pixelRatio
		w.byte(0)   // flags
		w.byte(0)   // more
		w.byte(0)   // idiom
		w.str("en-US")
		w.str("Pixel")
		w.str("Google Pixel")
		w.points(56)
		w.points(112)
		w.u32(35) // SDK_INT
		w.byte(1) // thermal
		w.byte(1) // lowPower
		w.byte(1) // firstDayOfWeek
		w.str("h12")
		w.str("metric")
		w.str("celsius")
		w.str("US")
		w.byte(third)
		w.byte(0) // no display
		w.str("") // openedURL
		w.byte(0) // fourth
		w.byte(0) // fifth
		w.byte(0) // interfaceOrientation
		w.byte(0) // a11y
		w.byte(0) // otherAudioPlaying
		if includeSixth {
			w.byte(sixth)
		}
		return w.buf
	}

	// Legacy runtime without 6th capability byte -> Env.Purchases is false.
	envLegacy := readEnvironment(&reader{buf: buildEnvPayload(capExtendedMessages, false, 0)})
	if envLegacy.Purchases {
		t.Errorf("legacy runtime without 6th byte: Env.Purchases = true, want false")
	}

	// Standalone APK (6th byte present without capPurchases) -> Env.Purchases is false.
	envStandalone := readEnvironment(&reader{buf: buildEnvPayload(capExtendedMessages, true, capDeviceCredential)})
	if envStandalone.Purchases {
		t.Errorf("standalone APK without capPurchases: Env.Purchases = true, want false")
	}

	// capPurchases without capExtendedMessages -> Env.Purchases is false.
	envNoExt := readEnvironment(&reader{buf: buildEnvPayload(0, true, capPurchases)})
	if envNoExt.Purchases {
		t.Errorf("capPurchases without capExtendedMessages: Env.Purchases = true, want false")
	}

	// Embedded host with billing bridge registered -> Env.Purchases is true.
	envEmbedded := readEnvironment(&reader{buf: buildEnvPayload(capExtendedMessages, true, capDeviceCredential|capPurchases)})
	if !envEmbedded.Purchases {
		t.Errorf("embedded runtime with capPurchases: Env.Purchases = false, want true")
	}
}

func TestPurchasesWireRoundTrip(t *testing.T) {
	// Verify encodePurchaseRequest for every command.
	reqBytes, err := encodePurchaseRequest(2, 11, &driver.PurchaseRequest{
		Command:      driver.PurchaseBuy,
		Product:      "com.example.pro.monthly",
		AccountToken: "123e4567-e89b-12d3-a456-426614174000",
		Quantity:     2,
		Offer: &driver.PromotionalOffer{
			ID:        "offer-token-1",
			KeyID:     "key-1",
			Nonce:     "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
			Signature: []byte{1, 2, 3},
			Timestamp: 1700000000123,
		},
	})
	if err != nil {
		t.Fatalf("encodePurchaseRequest: %v", err)
	}
	for _, want := range []string{`"surface":2`, `"count":11`, `"command":"buy"`, `"product":"com.example.pro.monthly"`, `"accountToken":"123e4567-e89b-12d3-a456-426614174000"`, `"quantity":2`, `"offer-token-1"`} {
		if !strings.Contains(string(reqBytes), want) {
			t.Errorf("encoded buy request missing %s: %s", want, reqBytes)
		}
	}

	// Verify decodePurchaseReply on invalid JSON and malformed update.
	if _, _, ok := decodePurchaseReply([]byte("not json")); ok {
		t.Errorf("decodePurchaseReply accepted malformed JSON")
	}
	if _, _, ok := decodePurchaseReply([]byte(`{"update":true}`)); ok {
		t.Errorf("decodePurchaseReply accepted update without transaction")
	}

	// Verify unsolicited transaction update decodes to EventPurchaseUpdate on surface 0.
	surf, ev, ok := decodePurchaseReply([]byte(`{"update":true,"transaction":{"id":"GPA.1","productID":"pro","productType":"autoRenewable","purchaseDate":1733800000000,"quantity":1,"accountToken":"123e4567-e89b-12d3-a456-426614174000","signed":"play-token-abc","verified":true}}`))
	if !ok || surf != 0 || ev.Kind != driver.EventPurchaseUpdate {
		t.Fatalf("update decode = surf:%d ev:%+v ok:%v", surf, ev, ok)
	}
	tr, _ := ev.Data.(*driver.Transaction)
	if tr == nil || tr.ID != "GPA.1" || tr.Signed != "play-token-abc" || tr.AccountToken != "123e4567-e89b-12d3-a456-426614174000" || !tr.Verified || !tr.PurchaseDate.Equal(time.UnixMilli(1733800000000)) {
		t.Fatalf("unexpected decoded transaction update: %+v", tr)
	}
}

func TestPurchasesJava(t *testing.T) {
	javac, java := androidJDK(t)
	classes := t.TempDir()

	args := []string{
		"-encoding", "UTF-8", "-d", classes,
		filepath.Join("java", "dev", "oneo", "nsgo", "NsgoBillingBridge.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "Purchases.java"),
	}
	if err := filepath.WalkDir(filepath.Join("testdata", "purchases"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".java") {
			args = append(args, path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}

	type testStep struct {
		mode    string
		surface uint32
		count   uint32
		req     driver.PurchaseRequest
	}
	steps := []testStep{
		// 1: No bridge -> unavailable.
		{mode: "none", surface: 0, count: 1, req: driver.PurchaseRequest{Command: driver.PurchaseProducts, IDs: []string{"com.example.pro.monthly"}}},
		// 2: Query products (subscription + consumable) with duplicate callback guard.
		{mode: "minimal", surface: 0, count: 2, req: driver.PurchaseRequest{Command: driver.PurchaseProducts, IDs: []string{"com.example.pro.monthly", "com.example.coins.100"}}},
		// 3: Buy subscription on surface 7 with AccountToken + PromotionalOffer -> receives surface 7 Activity and returns Play purchase token in Signed.
		{mode: "minimal", surface: 7, count: 3, req: driver.PurchaseRequest{
			Command:      driver.PurchaseBuy,
			Product:      "com.example.pro.monthly",
			AccountToken: "123e4567-e89b-12d3-a456-426614174000",
			Quantity:     1,
			Offer: &driver.PromotionalOffer{
				ID:        "offer-token-promo",
				KeyID:     "key-1",
				Nonce:     "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
				Signature: []byte{1, 2, 3},
				Timestamp: 1700000000123,
			},
		}},
		// 4: Buy cancelled.
		{mode: "minimal", surface: 0, count: 4, req: driver.PurchaseRequest{Command: driver.PurchaseBuy, Product: "com.example.cancel", Quantity: 1}},
		// 5: Buy pending.
		{mode: "minimal", surface: 0, count: 5, req: driver.PurchaseRequest{Command: driver.PurchaseBuy, Product: "com.example.pending", Quantity: 1}},
		// 6: Buy failed with Play Billing error message.
		{mode: "minimal", surface: 0, count: 6, req: driver.PurchaseRequest{Command: driver.PurchaseBuy, Product: "com.example.fail", Quantity: 1}},
		// 7: Synchronous bridge exception caught and returned as failed.
		{mode: "minimal", surface: 0, count: 7, req: driver.PurchaseRequest{Command: driver.PurchaseBuy, Product: "com.example.throw", Quantity: 1}},
		// 8: Current entitlements.
		{mode: "minimal", surface: 0, count: 8, req: driver.PurchaseRequest{Command: driver.PurchaseEntitlements}},
		// 9: Finish known transaction -> success.
		{mode: "minimal", surface: 0, count: 9, req: driver.PurchaseRequest{Command: driver.PurchaseFinish, Transaction: "GPA.3311-2222-3333-44444"}},
		// 10: Finish already-finished transaction -> notFound.
		{mode: "minimal", surface: 0, count: 10, req: driver.PurchaseRequest{Command: driver.PurchaseFinish, Transaction: "GPA.3311-2222-3333-44444"}},
		// 11: Sync purchases.
		{mode: "minimal", surface: 0, count: 11, req: driver.PurchaseRequest{Command: driver.PurchaseSync}},
		// 12: Default manageSubscriptions -> unavailable.
		{mode: "minimal", surface: 0, count: 12, req: driver.PurchaseRequest{Command: driver.PurchaseManageSubscriptions}},
		// 13: Default requestRefund -> unavailable (Google Play has no in-app refund sheet).
		{mode: "minimal", surface: 0, count: 13, req: driver.PurchaseRequest{Command: driver.PurchaseRefund, Transaction: "GPA.3311-2222-3333-44444"}},
		// 14: Overridden manageSubscriptions -> success.
		{mode: "full", surface: 0, count: 14, req: driver.PurchaseRequest{Command: driver.PurchaseManageSubscriptions}},
		// 15: Overridden requestRefund -> success.
		{mode: "full", surface: 0, count: 15, req: driver.PurchaseRequest{Command: driver.PurchaseRefund, Transaction: "tx-ok"}},
		// 16: Overridden requestRefund -> cancelled.
		{mode: "full", surface: 0, count: 16, req: driver.PurchaseRequest{Command: driver.PurchaseRefund, Transaction: "tx-cancel"}},
	}

	var stdin bytes.Buffer
	for _, st := range steps {
		payload, err := encodePurchaseRequest(st.surface, st.count, &st.req)
		if err != nil {
			t.Fatalf("encode step %d: %v", st.count, err)
		}
		stdin.WriteString(st.mode)
		stdin.WriteByte('\t')
		stdin.Write(payload)
		stdin.WriteByte('\n')
	}

	cmd := exec.CommandContext(t.Context(), java, "-cp", classes, "dev.oneo.nsgo.PurchasesCheck")
	cmd.Stdin = &stdin
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("PurchasesCheck failed: %v\n%s", err, out)
	}

	lines := nonEmptyLines(string(out))
	// 16 request answers + 1 unsolicited transaction update = 17 lines (duplicate callbacks suppressed).
	if len(lines) != len(steps)+1 {
		t.Fatalf("got %d output lines, want %d:\n%s", len(lines), len(steps)+1, out)
	}

	type reply struct {
		surface uint32
		ans     driver.PurchaseAnswer
	}
	replies := map[uint32]reply{}
	var updates []driver.Transaction
	for _, line := range lines {
		surf, ev, ok := decodePurchaseReply([]byte(line))
		if !ok {
			t.Fatalf("decodePurchaseReply(%q) failed", line)
		}
		switch ev.Kind {
		case driver.EventPurchase:
			a, _ := ev.Data.(*driver.PurchaseAnswer)
			if a == nil {
				t.Fatalf("nil PurchaseAnswer for %q", line)
			}
			if _, dup := replies[ev.Count]; dup {
				t.Fatalf("duplicate reply for count %d", ev.Count)
			}
			replies[ev.Count] = reply{surface: surf, ans: *a}
		case driver.EventPurchaseUpdate:
			tr, _ := ev.Data.(*driver.Transaction)
			if tr == nil || surf != 0 {
				t.Fatalf("bad EventPurchaseUpdate surf=%d data=%T", surf, ev.Data)
			}
			updates = append(updates, *tr)
		default:
			t.Fatalf("unexpected event kind %v for %q", ev.Kind, line)
		}
	}

	// Verify 1: no bridge -> unavailable.
	if r := replies[1]; r.ans.Error != driver.PurchasesUnavailable {
		t.Errorf("step 1 (no bridge): got %+v, want unavailable", r)
	}

	// Verify 2: products.
	wantProducts := []driver.Product{
		{
			ID:           "com.example.pro.monthly",
			Type:         driver.ProductAutoRenewable,
			Title:        "Pro Monthly",
			Description:  "Full access",
			DisplayPrice: "$4.99",
			Price:        "4.99",
			CurrencyCode: "USD",
			Subscription: &driver.Subscription{
				GroupID: "base-monthly",
				Period:  driver.SubscriptionPeriod{Unit: driver.PeriodMonth, Value: 1},
				IntroductoryOffer: &driver.SubscriptionOffer{
					DisplayPrice: "$0.00",
					Period:       driver.SubscriptionPeriod{Unit: driver.PeriodDay, Value: 7},
					PeriodCount:  1,
					PaymentMode:  driver.OfferFreeTrial,
				},
				Offers: []driver.SubscriptionOffer{
					{
						ID:           "offer-token-promo",
						DisplayPrice: "$2.99",
						Period:       driver.SubscriptionPeriod{Unit: driver.PeriodMonth, Value: 1},
						PeriodCount:  3,
						PaymentMode:  driver.OfferPayAsYouGo,
					},
				},
			},
		},
		{
			ID:           "com.example.coins.100",
			Type:         driver.ProductConsumable,
			Title:        "100 Coins",
			Description:  "In-game currency",
			DisplayPrice: "$0.99",
			Price:        "0.99",
			CurrencyCode: "USD",
		},
	}
	if r := replies[2]; r.ans.Error != "" || !reflect.DeepEqual(r.ans.Products, wantProducts) {
		t.Errorf("step 2 (products):\n got: %+v\nwant: %+v", r.ans.Products, wantProducts)
	}

	// Verify 3: buy on surface 7 carrying Play purchase token in Transaction.Signed.
	if r := replies[3]; r.surface != 7 || r.ans.Error != "" || r.ans.Transaction == nil {
		t.Fatalf("step 3 (buy): got %+v", r)
	} else {
		tx := r.ans.Transaction
		if tx.ID != "GPA.3311-2222-3333-44444" ||
			tx.OriginalID != "GPA.3311-0000-0000-00001" ||
			tx.ProductID != "com.example.pro.monthly" ||
			tx.ProductType != driver.ProductAutoRenewable ||
			!tx.PurchaseDate.Equal(time.UnixMilli(1733800000000)) ||
			!tx.ExpirationDate.Equal(time.UnixMilli(1736478400000)) ||
			!tx.RevocationDate.IsZero() ||
			tx.Quantity != 1 ||
			tx.AccountToken != "123e4567-e89b-12d3-a456-426614174000" ||
			tx.Environment != "Production" ||
			tx.Signed != "play-purchase-token-xyz-overlay-activity" ||
			!tx.Verified {
			t.Errorf("step 3 (buy) unexpected transaction: %+v", tx)
		}
	}

	// Verify 4, 5, 6, 7: cancelled, pending, failed, thrown exception.
	if r := replies[4]; r.ans.Error != driver.PurchaseCancelled {
		t.Errorf("step 4 (cancelled): got %+v", r)
	}
	if r := replies[5]; r.ans.Error != driver.PurchasePending {
		t.Errorf("step 5 (pending): got %+v", r)
	}
	if r := replies[6]; r.ans.Error != driver.PurchaseFailed || r.ans.Message != "billing response 7: item already owned" {
		t.Errorf("step 6 (failed): got %+v", r)
	}
	if r := replies[7]; r.ans.Error != driver.PurchaseFailed || !strings.Contains(r.ans.Message, "bridge exploded") {
		t.Errorf("step 7 (exception): got %+v", r)
	}

	// Verify 8: entitlements.
	if r := replies[8]; r.ans.Error != "" || len(r.ans.Transactions) != 1 || r.ans.Transactions[0].Signed != "play-purchase-token-entitlement" {
		t.Errorf("step 8 (entitlements): got %+v", r)
	}

	// Verify 9 & 10: finish success then notFound.
	if r := replies[9]; r.ans.Error != "" {
		t.Errorf("step 9 (finish ok): got %+v", r)
	}
	if r := replies[10]; r.ans.Error != driver.PurchaseNotFound {
		t.Errorf("step 10 (finish notFound): got %+v", r)
	}

	// Verify 11: sync.
	if r := replies[11]; r.ans.Error != "" {
		t.Errorf("step 11 (sync): got %+v", r)
	}

	// Verify 12 & 13: default manageSubscriptions and requestRefund -> unavailable.
	if r := replies[12]; r.ans.Error != driver.PurchasesUnavailable {
		t.Errorf("step 12 (default manageSubscriptions): got %+v", r)
	}
	if r := replies[13]; r.ans.Error != driver.PurchasesUnavailable {
		t.Errorf("step 13 (default requestRefund): got %+v", r)
	}

	// Verify 14, 15, 16: overridden manageSubscriptions & requestRefund.
	if r := replies[14]; r.ans.Error != "" {
		t.Errorf("step 14 (manageSubscriptions): got %+v", r)
	}
	if r := replies[15]; r.ans.Error != "" || r.ans.RefundStatus != driver.RefundSuccess {
		t.Errorf("step 15 (refund success): got %+v", r)
	}
	if r := replies[16]; r.ans.Error != "" || r.ans.RefundStatus != driver.RefundCancelled {
		t.Errorf("step 16 (refund cancelled): got %+v", r)
	}

	// Verify unsolicited transaction update.
	if len(updates) != 1 || updates[0].ID != "GPA.9999-8888-7777-66666" || updates[0].Signed != "play-renewal-purchase-token-999" || !updates[0].Verified {
		t.Errorf("unsolicited updates: got %+v", updates)
	}
}

func TestPurchasesEngineLifecycle(t *testing.T) {
	runJavaEngineCheck(t, "BillingLifecycleCheck")
}
