package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"golang.org/x/oauth2/google"
)

type recordedPlayRequest struct {
	Method   string
	Path     string
	Query    string
	Mutation bool
}

type fakePlayMonetizationServer struct {
	t   *testing.T
	pkg string

	mu               sync.Mutex
	requests         []recordedPlayRequest
	oneTimeProducts  map[string]playOneTimeProduct
	oneTimeOffers    map[string]map[string]playOneTimeOffer // "productId/poId" -> offerId -> offer
	subscriptions    map[string]playSubscription
	subOffers        map[string]map[string]playSubscriptionOffer // "productId/basePlanId" -> offerId -> offer
	pageLimit        int                                         // optional pagination size for list offers
	convertRegionVer string
}

func newFakePlayMonetizationServer(t *testing.T, pkg string) (*fakePlayMonetizationServer, *googlePlayClient) {
	t.Helper()
	f := &fakePlayMonetizationServer{
		t:                t,
		pkg:              pkg,
		oneTimeProducts:  make(map[string]playOneTimeProduct),
		oneTimeOffers:    make(map[string]map[string]playOneTimeOffer),
		subscriptions:    make(map[string]playSubscription),
		subOffers:        make(map[string]map[string]playSubscriptionOffer),
		convertRegionVer: "2025/01",
	}
	srv := httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(srv.Close)
	client := &googlePlayClient{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
	}
	return f, client
}

func (f *fakePlayMonetizationServer) mutationCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, r := range f.requests {
		if r.Mutation {
			n++
		}
	}
	return n
}

func (f *fakePlayMonetizationServer) resetRequests() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = nil
}

func (f *fakePlayMonetizationServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	prefix := "/androidpublisher/v3/applications/" + f.pkg
	if !strings.HasPrefix(r.URL.Path, prefix) {
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "unknown app path "+r.URL.Path)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, prefix)

	isMutation := r.Method != http.MethodGet && rest != "/pricing:convertRegionPrices"
	f.requests = append(f.requests, recordedPlayRequest{
		Method:   r.Method,
		Path:     rest,
		Query:    r.URL.RawQuery,
		Mutation: isMutation,
	})

	switch {
	case r.Method == http.MethodPost && rest == "/pricing:convertRegionPrices":
		f.handleConvertPrices(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(rest, "/oneTimeProducts/") && !strings.Contains(strings.TrimPrefix(rest, "/oneTimeProducts/"), "/"):
		id := strings.TrimPrefix(rest, "/oneTimeProducts/")
		p, ok := f.oneTimeProducts[id]
		if !ok {
			writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "one-time product not found: "+id)
			return
		}
		writePlayIAPJSON(w, http.StatusOK, p)
	case r.Method == http.MethodPatch && strings.HasPrefix(rest, "/onetimeproducts/"):
		id := strings.TrimPrefix(rest, "/onetimeproducts/")
		f.handlePatchOneTimeProduct(w, r, id)
	case r.Method == http.MethodPost && strings.HasPrefix(rest, "/oneTimeProducts/") && strings.HasSuffix(rest, "/purchaseOptions:batchUpdateStates"):
		id := strings.TrimSuffix(strings.TrimPrefix(rest, "/oneTimeProducts/"), "/purchaseOptions:batchUpdateStates")
		f.handleBatchUpdatePOStates(w, r, id)
	case strings.HasPrefix(rest, "/oneTimeProducts/") && strings.Contains(rest, "/purchaseOptions/"):
		f.handleOneTimeOffers(w, r, rest)
	case r.Method == http.MethodGet && strings.HasPrefix(rest, "/subscriptions/") && !strings.Contains(strings.TrimPrefix(rest, "/subscriptions/"), "/"):
		id := strings.TrimPrefix(rest, "/subscriptions/")
		sub, ok := f.subscriptions[id]
		if !ok {
			writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "subscription not found: "+id)
			return
		}
		writePlayIAPJSON(w, http.StatusOK, sub)
	case r.Method == http.MethodPost && rest == "/subscriptions":
		f.handleCreateSubscription(w, r)
	case r.Method == http.MethodPatch && strings.HasPrefix(rest, "/subscriptions/") && !strings.Contains(strings.TrimPrefix(rest, "/subscriptions/"), "/"):
		id := strings.TrimPrefix(rest, "/subscriptions/")
		f.handlePatchSubscription(w, r, id)
	case strings.HasPrefix(rest, "/subscriptions/") && strings.Contains(rest, "/basePlans/"):
		f.handleSubscriptionBasePlansAndOffers(w, r, rest)
	default:
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", fmt.Sprintf("unhandled %s %s", r.Method, rest))
	}
}

func (f *fakePlayMonetizationServer) handleConvertPrices(w http.ResponseWriter, r *http.Request) {
	var req playConvertRegionPricesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	units, _ := strconv.ParseInt(normPlayMoneyUnits(req.Price.Units), 10, 64)
	jpyUnits := units * 150
	if jpyUnits == 0 && req.Price.Nanos > 0 {
		jpyUnits = 150
	}
	resp := playConvertRegionPricesResponse{
		ConvertedRegionPrices: map[string]playConvertedRegionPrice{
			"US": {RegionCode: "US", Price: normalizePlayMoney(req.Price)},
			"JP": {RegionCode: "JP", Price: playMoney{CurrencyCode: "JPY", Units: strconv.FormatInt(jpyUnits, 10)}},
			"GB": {RegionCode: "GB", Price: playMoney{CurrencyCode: "GBP", Units: normPlayMoneyUnits(req.Price.Units), Nanos: req.Price.Nanos}},
		},
		ConvertedOtherRegionsPrice: &playConvertedOtherRegionsPrice{
			USDPrice: &playMoney{CurrencyCode: "USD", Units: normPlayMoneyUnits(req.Price.Units), Nanos: req.Price.Nanos},
			EURPrice: &playMoney{CurrencyCode: "EUR", Units: normPlayMoneyUnits(req.Price.Units), Nanos: req.Price.Nanos},
		},
		RegionVersion: &playRegionVersion{Version: f.convertRegionVer},
	}
	writePlayIAPJSON(w, http.StatusOK, resp)
}

func (f *fakePlayMonetizationServer) handlePatchOneTimeProduct(w http.ResponseWriter, r *http.Request, id string) {
	if r.URL.Query().Get("regionsVersion.version") == "" {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "regionsVersion.version is required")
		return
	}
	allowMissing := r.URL.Query().Get("allowMissing") == "true"
	existing, exists := f.oneTimeProducts[id]
	if !exists && !allowMissing {
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "product does not exist")
		return
	}
	if r.URL.Query().Get("updateMask") == "" {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "updateMask is required")
		return
	}
	var incoming playOneTimeProduct
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	existingStates := make(map[string]string)
	for _, po := range existing.PurchaseOptions {
		existingStates[po.PurchaseOptionID] = po.State
	}
	for i := range incoming.PurchaseOptions {
		if st := existingStates[incoming.PurchaseOptions[i].PurchaseOptionID]; st != "" {
			incoming.PurchaseOptions[i].State = st
		} else {
			incoming.PurchaseOptions[i].State = "DRAFT"
		}
	}
	incoming.PackageName = f.pkg
	incoming.ProductID = id
	incoming.RegionsVersion = &playRegionVersion{Version: r.URL.Query().Get("regionsVersion.version")}
	f.oneTimeProducts[id] = incoming
	writePlayIAPJSON(w, http.StatusOK, incoming)
}

func (f *fakePlayMonetizationServer) handleBatchUpdatePOStates(w http.ResponseWriter, r *http.Request, productID string) {
	p, ok := f.oneTimeProducts[productID]
	if !ok {
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "product not found")
		return
	}
	var body struct {
		Requests []playPurchaseOptionStateRequest `json:"requests"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	for _, req := range body.Requests {
		if req.ActivatePurchaseOptionRequest != nil {
			for i := range p.PurchaseOptions {
				if p.PurchaseOptions[i].PurchaseOptionID == req.ActivatePurchaseOptionRequest.PurchaseOptionID {
					p.PurchaseOptions[i].State = "ACTIVE"
				}
			}
		}
		if req.DeactivatePurchaseOptionRequest != nil {
			for i := range p.PurchaseOptions {
				if p.PurchaseOptions[i].PurchaseOptionID == req.DeactivatePurchaseOptionRequest.PurchaseOptionID {
					p.PurchaseOptions[i].State = "INACTIVE"
				}
			}
		}
	}
	f.oneTimeProducts[productID] = p
	writePlayIAPJSON(w, http.StatusOK, map[string]any{"oneTimeProducts": []playOneTimeProduct{p}})
}

func (f *fakePlayMonetizationServer) handleOneTimeOffers(w http.ResponseWriter, r *http.Request, rest string) {
	trimmed := strings.TrimPrefix(rest, "/oneTimeProducts/")
	parts := strings.Split(trimmed, "/")
	// Expected: [productId, "purchaseOptions", poId, "offers..." ...]
	if len(parts) < 4 || parts[1] != "purchaseOptions" {
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "bad offer path "+rest)
		return
	}
	productID, poID := parts[0], parts[2]
	key := productID + "/" + poID

	switch {
	case r.Method == http.MethodGet && len(parts) == 4 && parts[3] == "offers":
		offersMap := f.oneTimeOffers[key]
		ids := sortedMapKeys(offersMap)
		list := make([]playOneTimeOffer, 0, len(ids))
		for _, id := range ids {
			list = append(list, offersMap[id])
		}
		resp := playOneTimeOffersListResponse{}
		if f.pageLimit > 0 {
			start := 0
			if tok := r.URL.Query().Get("pageToken"); tok != "" {
				start, _ = strconv.Atoi(tok)
			}
			end := min(start+f.pageLimit, len(list))
			resp.OneTimeProductOffers = list[start:end]
			if end < len(list) {
				resp.NextPageToken = strconv.Itoa(end)
			}
		} else {
			resp.OneTimeProductOffers = list
		}
		writePlayIAPJSON(w, http.StatusOK, resp)

	case r.Method == http.MethodPost && len(parts) == 4 && parts[3] == "offers:batchUpdate":
		var body struct {
			Requests []playOneTimeOfferBatchUpdateItem `json:"requests"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
			return
		}
		if f.oneTimeOffers[key] == nil {
			f.oneTimeOffers[key] = make(map[string]playOneTimeOffer)
		}
		var out []playOneTimeOffer
		for _, item := range body.Requests {
			if item.RegionsVersion.Version == "" || item.UpdateMask == "" {
				writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "regionsVersion and updateMask required")
				return
			}
			offer := item.OneTimeProductOffer
			if prev, ok := f.oneTimeOffers[key][offer.OfferID]; ok {
				offer.State = prev.State
			} else if !item.AllowMissing {
				writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "offer not found")
				return
			} else {
				offer.State = "DRAFT"
			}
			f.oneTimeOffers[key][offer.OfferID] = offer
			out = append(out, offer)
		}
		writePlayIAPJSON(w, http.StatusOK, map[string]any{"oneTimeProductOffers": out})

	case r.Method == http.MethodPost && len(parts) == 5 && parts[3] == "offers" && (strings.HasSuffix(parts[4], ":activate") || strings.HasSuffix(parts[4], ":deactivate")):
		activate := strings.HasSuffix(parts[4], ":activate")
		offerID := strings.TrimSuffix(strings.TrimSuffix(parts[4], ":activate"), ":deactivate")
		offer, ok := f.oneTimeOffers[key][offerID]
		if !ok {
			writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "offer not found")
			return
		}
		if activate {
			offer.State = "ACTIVE"
		} else {
			offer.State = "INACTIVE"
		}
		f.oneTimeOffers[key][offerID] = offer
		writePlayIAPJSON(w, http.StatusOK, offer)

	default:
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "unhandled otp offer route "+rest)
	}
}

func (f *fakePlayMonetizationServer) handleCreateSubscription(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("productId")
	if id == "" || r.URL.Query().Get("regionsVersion.version") == "" {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "productId and regionsVersion.version required")
		return
	}
	if _, exists := f.subscriptions[id]; exists {
		writePlayJSONError(w, http.StatusConflict, "ALREADY_EXISTS", "subscription already exists")
		return
	}
	var sub playSubscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	sub.PackageName = f.pkg
	sub.ProductID = id
	for i := range sub.BasePlans {
		sub.BasePlans[i].State = "DRAFT"
	}
	f.subscriptions[id] = sub
	writePlayIAPJSON(w, http.StatusOK, sub)
}

func (f *fakePlayMonetizationServer) handlePatchSubscription(w http.ResponseWriter, r *http.Request, id string) {
	if r.URL.Query().Get("updateMask") == "" || r.URL.Query().Get("regionsVersion.version") == "" {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "updateMask and regionsVersion.version required")
		return
	}
	existing, exists := f.subscriptions[id]
	if !exists {
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "subscription not found")
		return
	}
	var incoming playSubscription
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return
	}
	existingStates := make(map[string]string)
	for _, bp := range existing.BasePlans {
		existingStates[bp.BasePlanID] = bp.State
	}
	for i := range incoming.BasePlans {
		if st := existingStates[incoming.BasePlans[i].BasePlanID]; st != "" {
			incoming.BasePlans[i].State = st
		} else {
			incoming.BasePlans[i].State = "DRAFT"
		}
	}
	incoming.PackageName = f.pkg
	incoming.ProductID = id
	f.subscriptions[id] = incoming
	writePlayIAPJSON(w, http.StatusOK, incoming)
}

func (f *fakePlayMonetizationServer) handleSubscriptionBasePlansAndOffers(w http.ResponseWriter, r *http.Request, rest string) {
	trimmed := strings.TrimPrefix(rest, "/subscriptions/")
	parts := strings.Split(trimmed, "/")
	if len(parts) < 3 || parts[1] != "basePlans" {
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "bad basePlan path "+rest)
		return
	}
	productID := parts[0]

	// Activate / deactivate base plan.
	if len(parts) == 3 && r.Method == http.MethodPost && (strings.HasSuffix(parts[2], ":activate") || strings.HasSuffix(parts[2], ":deactivate")) {
		activate := strings.HasSuffix(parts[2], ":activate")
		bpID := strings.TrimSuffix(strings.TrimSuffix(parts[2], ":activate"), ":deactivate")
		sub, ok := f.subscriptions[productID]
		if !ok {
			writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "subscription not found")
			return
		}
		found := false
		for i := range sub.BasePlans {
			if sub.BasePlans[i].BasePlanID == bpID {
				if activate {
					sub.BasePlans[i].State = "ACTIVE"
				} else {
					sub.BasePlans[i].State = "INACTIVE"
				}
				found = true
			}
		}
		if !found {
			writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "base plan not found")
			return
		}
		f.subscriptions[productID] = sub
		writePlayIAPJSON(w, http.StatusOK, sub)
		return
	}

	bpID := parts[2]
	key := productID + "/" + bpID
	switch {
	case r.Method == http.MethodGet && len(parts) == 4 && parts[3] == "offers":
		offersMap := f.subOffers[key]
		ids := sortedMapKeys(offersMap)
		list := make([]playSubscriptionOffer, 0, len(ids))
		for _, id := range ids {
			list = append(list, offersMap[id])
		}
		resp := playSubOffersListResponse{}
		if f.pageLimit > 0 {
			start := 0
			if tok := r.URL.Query().Get("pageToken"); tok != "" {
				start, _ = strconv.Atoi(tok)
			}
			end := min(start+f.pageLimit, len(list))
			resp.SubscriptionOffers = list[start:end]
			if end < len(list) {
				resp.NextPageToken = strconv.Itoa(end)
			}
		} else {
			resp.SubscriptionOffers = list
		}
		writePlayIAPJSON(w, http.StatusOK, resp)

	case r.Method == http.MethodPost && len(parts) == 4 && parts[3] == "offers":
		offerID := r.URL.Query().Get("offerId")
		if offerID == "" || r.URL.Query().Get("regionsVersion.version") == "" {
			writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "offerId and regionsVersion.version required")
			return
		}
		var offer playSubscriptionOffer
		if err := json.NewDecoder(r.Body).Decode(&offer); err != nil {
			writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
			return
		}
		if f.subOffers[key] == nil {
			f.subOffers[key] = make(map[string]playSubscriptionOffer)
		}
		offer.PackageName = f.pkg
		offer.ProductID = productID
		offer.BasePlanID = bpID
		offer.OfferID = offerID
		offer.State = "DRAFT"
		f.subOffers[key][offerID] = offer
		writePlayIAPJSON(w, http.StatusOK, offer)

	case r.Method == http.MethodPatch && len(parts) == 5 && parts[3] == "offers":
		offerID := parts[4]
		if r.URL.Query().Get("updateMask") == "" || r.URL.Query().Get("regionsVersion.version") == "" {
			writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "updateMask and regionsVersion.version required")
			return
		}
		prev, ok := f.subOffers[key][offerID]
		if !ok {
			writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "subscription offer not found")
			return
		}
		var offer playSubscriptionOffer
		if err := json.NewDecoder(r.Body).Decode(&offer); err != nil {
			writePlayJSONError(w, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
			return
		}
		offer.PackageName = f.pkg
		offer.ProductID = productID
		offer.BasePlanID = bpID
		offer.OfferID = offerID
		offer.State = prev.State
		f.subOffers[key][offerID] = offer
		writePlayIAPJSON(w, http.StatusOK, offer)

	case r.Method == http.MethodPost && len(parts) == 5 && parts[3] == "offers" && (strings.HasSuffix(parts[4], ":activate") || strings.HasSuffix(parts[4], ":deactivate")):
		activate := strings.HasSuffix(parts[4], ":activate")
		offerID := strings.TrimSuffix(strings.TrimSuffix(parts[4], ":activate"), ":deactivate")
		offer, ok := f.subOffers[key][offerID]
		if !ok {
			writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "subscription offer not found")
			return
		}
		if activate {
			offer.State = "ACTIVE"
		} else {
			offer.State = "INACTIVE"
		}
		f.subOffers[key][offerID] = offer
		writePlayIAPJSON(w, http.StatusOK, offer)

	default:
		writePlayJSONError(w, http.StatusNotFound, "NOT_FOUND", "unhandled subscription route "+rest)
	}
}

func writePlayIAPJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writePlayJSONError(w http.ResponseWriter, status int, code, msg string) {
	writePlayIAPJSON(w, status, map[string]any{
		"error": map[string]any{
			"code":    status,
			"status":  code,
			"message": msg,
		},
	})
}

const sampleCatalogYAML = `version: 1
default_locale: en-US
app_store:
  base_territory: USA
google_play:
  package_name: dev.example.orbit
one_time_products:
  - id: pro_unlock
    type: non_consumable
    reference_name: Pro Unlock
    localizations:
      en-US:
        title: Pro Unlock
        description: Unlock every offline feature forever.
      zh-Hans:
        title: 专业版解锁
        description: 永久解锁所有离线功能。
    purchase_options:
      - id: buy-standard
        state: active
        buy:
          legacy_compatible: true
        price:
          currency: USD
          amount: "4.99"
        regional_prices:
          JP:
            currency: JPY
            amount: "650"
        offers:
          - id: launch-discount
            state: active
            type: discounted
            relative_discount: 0.25
            start_time: "2026-12-01T00:00:00Z"
            end_time: "2026-12-31T23:59:59Z"
            offer_tags:
              - launch-promo
subscriptions:
  - id: pro_membership
    reference_name: Pro Membership
    group: pro
    group_level: 1
    localizations:
      en-US:
        title: Pro Membership
        description: Sync and cloud backups across devices.
        benefits:
          - Unlimited cloud sync
          - Priority support
      zh-Hans:
        title: 专业会员
        description: 跨设备同步与云端备份。
        benefits:
          - 无限云同步
          - 优先支持
    base_plans:
      - id: monthly
        state: active
        type: auto_renewing
        billing_period: P1M
        grace_period: P7D
        account_hold_period: P30D
        proration_mode: charge_on_next_billing_date
        resubscribe_state: active
        price:
          currency: USD
          amount: "9.99"
        regional_prices:
          JP:
            currency: JPY
            amount: "1200"
        offer_tags:
          - core-monthly
        offers:
          - id: free-trial-7d
            state: active
            eligibility:
              acquisition: any_subscription
            phases:
              - duration: P7D
                free: true
            offer_tags:
              - trial
          - id: intro-half-off
            state: active
            eligibility:
              acquisition: this_subscription
            phases:
              - duration: P7D
                free: true
              - duration: P1M
                recurrence_count: 3
                relative_discount: 0.5
`

func TestPlayProductsCreateAndIdempotentSecondRun(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"nsgo.yaml":           "name: Orbit\nid: dev.example.orbit\nversion: 1.0.0\n",
		"store/products.yaml": sampleCatalogYAML,
	})
	fake, client := newFakePlayMonetizationServer(t, "dev.example.orbit")

	// First run: creates one-time product + offer, subscription + monthly base plan + two offers, activates all.
	productsPath := filepath.Join(root, "store", "products.yaml")
	res1, err := publishPlayProducts(t.Context(), productsPath, nil, "", false, client)
	if err != nil {
		t.Fatalf("first publishPlayProducts failed: %v", err)
	}
	if res1.Created != 5 {
		t.Fatalf("first run Created = %d, want 5 (otp, otp-offer, sub, 2 sub-offers); actions=%+v", res1.Created, res1.Actions)
	}
	if res1.Activated != 5 {
		t.Fatalf("first run Activated = %d, want 5 (po, otp-offer, base-plan, 2 sub-offers); actions=%+v", res1.Activated, res1.Actions)
	}
	if res1.Updated != 0 || res1.Deactivated != 0 {
		t.Fatalf("first run unexpected updates/deactivations: %+v", res1)
	}

	// Verify one-time product stored on fake server.
	otp, ok := fake.oneTimeProducts["pro_unlock"]
	if !ok {
		t.Fatal("pro_unlock was not created")
	}
	if len(otp.Listings) != 2 || otp.Listings[0].LanguageCode != "en-US" || otp.Listings[1].LanguageCode != "zh-CN" {
		t.Fatalf("unexpected otp listings: %+v", otp.Listings)
	}
	if len(otp.PurchaseOptions) != 1 || otp.PurchaseOptions[0].State != "ACTIVE" {
		t.Fatalf("expected active purchase option, got %+v", otp.PurchaseOptions)
	}
	// Check regional conversion + JP override (650 JPY instead of 4*150=600 JPY).
	jpFound := false
	usFound := false
	for _, rc := range otp.PurchaseOptions[0].RegionalPricingAndAvailabilityConfigs {
		if rc.RegionCode == "JP" {
			jpFound = true
			if rc.Price == nil || rc.Price.CurrencyCode != "JPY" || rc.Price.Units != "650" {
				t.Fatalf("JP override not applied: %+v", rc)
			}
		}
		if rc.RegionCode == "US" {
			usFound = true
			if rc.Price == nil || rc.Price.CurrencyCode != "USD" || rc.Price.Units != "4" || rc.Price.Nanos != 990000000 {
				t.Fatalf("US price wrong: %+v", rc)
			}
		}
	}
	if !jpFound || !usFound {
		t.Fatalf("missing expected regions in %+v", otp.PurchaseOptions[0].RegionalPricingAndAvailabilityConfigs)
	}
	if offer := fake.oneTimeOffers["pro_unlock/buy-standard"]["launch-discount"]; offer.State != "ACTIVE" || offer.DiscountedOffer == nil {
		t.Fatalf("unexpected one-time offer: %+v", offer)
	}

	// Verify subscription stored on fake server.
	sub, ok := fake.subscriptions["pro_membership"]
	if !ok {
		t.Fatal("pro_membership was not created")
	}
	if len(sub.Listings) != 2 || sub.Listings[0].LanguageCode != "en-US" || sub.Listings[1].LanguageCode != "zh-CN" {
		t.Fatalf("unexpected subscription listings: %+v", sub.Listings)
	}
	if len(sub.BasePlans) != 1 || sub.BasePlans[0].State != "ACTIVE" {
		t.Fatalf("expected active monthly base plan, got %+v", sub.BasePlans)
	}
	bp := sub.BasePlans[0]
	if bp.AutoRenewingBasePlanType == nil || bp.AutoRenewingBasePlanType.BillingPeriodDuration != "P1M" ||
		bp.AutoRenewingBasePlanType.ProrationMode != "SUBSCRIPTION_PRORATION_MODE_CHARGE_ON_NEXT_BILLING_DATE" ||
		bp.AutoRenewingBasePlanType.ResubscribeState != "RESUBSCRIBE_STATE_ACTIVE" {
		t.Fatalf("unexpected base plan type: %+v", bp.AutoRenewingBasePlanType)
	}
	for _, rc := range bp.RegionalConfigs {
		if rc.RegionCode == "JP" && (rc.Price.CurrencyCode != "JPY" || rc.Price.Units != "1200") {
			t.Fatalf("subscription JP override not applied: %+v", rc)
		}
	}
	trialOffer := fake.subOffers["pro_membership/monthly"]["free-trial-7d"]
	if trialOffer.State != "ACTIVE" || len(trialOffer.Phases) != 1 || trialOffer.Phases[0].RecurrenceCount != 1 || trialOffer.Phases[0].Duration != "P7D" {
		t.Fatalf("unexpected free-trial offer: %+v", trialOffer)
	}
	if trialOffer.Targeting == nil || trialOffer.Targeting.AcquisitionRule == nil || trialOffer.Targeting.AcquisitionRule.Scope == nil || trialOffer.Targeting.AcquisitionRule.Scope.AnySubscriptionInApp == nil {
		t.Fatalf("unexpected acquisition targeting: %+v", trialOffer.Targeting)
	}

	// Second run: must be completely idempotent with ZERO mutations.
	fake.resetRequests()
	res2, err := publishPlayProducts(t.Context(), productsPath, nil, "", false, client)
	if err != nil {
		t.Fatalf("second publishPlayProducts failed: %v", err)
	}
	if got := fake.mutationCount(); got != 0 {
		t.Fatalf("second run sent %d mutating HTTP request(s), want 0; requests=%+v", got, fake.requests)
	}
	if res2.Created != 0 || res2.Updated != 0 || res2.Activated != 0 || res2.Deactivated != 0 {
		t.Fatalf("second run reported changes: %+v", res2)
	}
	if res2.Unchanged == 0 {
		t.Fatalf("second run should report unchanged resources: %+v", res2)
	}
}

func TestPlayProductsUpdateDeactivateAndDryRunDiff(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"store/products.yaml": sampleCatalogYAML,
	})
	fake, client := newFakePlayMonetizationServer(t, "dev.example.orbit")
	productsPath := filepath.Join(root, "store", "products.yaml")

	// Dry run before initial creation must make 0 mutations and report planned creates/activations.
	dry1, err := publishPlayProducts(t.Context(), productsPath, nil, "", true, client)
	if err != nil {
		t.Fatalf("initial dry-run failed: %v", err)
	}
	if fake.mutationCount() != 0 {
		t.Fatalf("dry-run made %d mutations, want 0", fake.mutationCount())
	}
	if dry1.Created != 5 || dry1.Activated != 5 {
		t.Fatalf("dry-run planned Created=%d Activated=%d, want 5/5", dry1.Created, dry1.Activated)
	}
	if len(fake.oneTimeProducts) != 0 || len(fake.subscriptions) != 0 {
		t.Fatal("dry-run mutated fake server state")
	}

	// Apply live.
	if _, err := publishPlayProducts(t.Context(), productsPath, nil, "", false, client); err != nil {
		t.Fatalf("live publish failed: %v", err)
	}

	// Seed an undeclared remote base plan to confirm patching preserves it.
	sub := fake.subscriptions["pro_membership"]
	sub.BasePlans = append(sub.BasePlans, playBasePlan{
		BasePlanID: "legacy-annual",
		State:      "ACTIVE",
		AutoRenewingBasePlanType: &playAutoRenewingBasePlan{
			BillingPeriodDuration: "P1Y",
		},
	})
	fake.subscriptions["pro_membership"] = sub

	// Update YAML: change OTP title, change JP sub price, deactivate free-trial offer.
	updatedYAML := strings.Replace(sampleCatalogYAML, "title: Pro Unlock", "title: Pro Unlock Plus", 1)
	updatedYAML = strings.Replace(updatedYAML, `amount: "1200"`, `amount: "1300"`, 1)
	updatedYAML = strings.Replace(updatedYAML, "- id: free-trial-7d\n            state: active", "- id: free-trial-7d\n            state: inactive", 1)
	writeFiles(t, root, map[string]string{"store/products.yaml": updatedYAML})

	// Dry run on diff: must detect 2 updates + 1 deactivate and make 0 mutations.
	fake.resetRequests()
	dry2, err := publishPlayProducts(t.Context(), productsPath, nil, "", true, client)
	if err != nil {
		t.Fatalf("update dry-run failed: %v", err)
	}
	if fake.mutationCount() != 0 {
		t.Fatalf("update dry-run made %d mutations, want 0", fake.mutationCount())
	}
	if dry2.Updated != 2 || dry2.Deactivated != 1 {
		t.Fatalf("update dry-run got Updated=%d Deactivated=%d, want 2/1; actions=%+v", dry2.Updated, dry2.Deactivated, dry2.Actions)
	}

	// Apply update live.
	fake.resetRequests()
	live2, err := publishPlayProducts(t.Context(), productsPath, nil, "", false, client)
	if err != nil {
		t.Fatalf("update live failed: %v", err)
	}
	if live2.Updated != 2 || live2.Deactivated != 1 {
		t.Fatalf("update live got Updated=%d Deactivated=%d, want 2/1", live2.Updated, live2.Deactivated)
	}
	if fake.subOffers["pro_membership/monthly"]["free-trial-7d"].State != "INACTIVE" {
		t.Fatalf("free-trial-7d not deactivated: %+v", fake.subOffers["pro_membership/monthly"]["free-trial-7d"])
	}
	// Verify legacy-annual base plan was preserved!
	if !slices.ContainsFunc(fake.subscriptions["pro_membership"].BasePlans, func(bp playBasePlan) bool {
		return bp.BasePlanID == "legacy-annual" && bp.State == "ACTIVE"
	}) {
		t.Fatalf("undeclared remote base plan legacy-annual was lost: %+v", fake.subscriptions["pro_membership"].BasePlans)
	}

	// Subsequent run must be idempotent again.
	fake.resetRequests()
	if _, err := publishPlayProducts(t.Context(), productsPath, nil, "", false, client); err != nil {
		t.Fatalf("post-update idempotent run failed: %v", err)
	}
	if fake.mutationCount() != 0 {
		t.Fatalf("post-update run sent %d mutations, want 0", fake.mutationCount())
	}
}

func TestPlayProductsDryRunOfflineWithoutCredentials(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"nsgo.yaml":           "name: Orbit\nid: dev.example.orbit\nversion: 1.0.0\n",
		"store/products.yaml": sampleCatalogYAML,
	})
	t.Setenv(googlePlayServiceAccountEnvVar, "")
	t.Setenv(googleAppCredentialsEnvVar, "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	origFind := findGoogleDefaultCredentials
	findGoogleDefaultCredentials = func(context.Context, ...string) (*google.Credentials, error) {
		return nil, errors.New("google: could not find default credentials")
	}
	t.Cleanup(func() { findGoogleDefaultCredentials = origFind })

	err := publishWithContext(t.Context(), publishOptions{
		store:    "play",
		products: "store/products.yaml",
		dryRun:   true,
	}, root)
	if err != nil {
		t.Fatalf("offline dry-run without credentials failed: %v", err)
	}
}

func TestPlayProductsValidationFailsBeforeAnyRequest(t *testing.T) {
	forbidSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected HTTP request %s %s during validation failure", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer forbidSrv.Close()
	client := &googlePlayClient{baseURL: forbidSrv.URL, httpClient: forbidSrv.Client()}

	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "wrong schema version",
			yaml: "version: 2\ngoogle_play:\n  package_name: dev.example.app\none_time_products: []\n",
			want: "version must be 1",
		},
		{
			name: "unknown YAML field",
			yaml: "version: 1\nunknown_field: true\n",
			want: "not found",
		},
		{
			name: "empty catalog",
			yaml: "version: 1\ngoogle_play:\n  package_name: dev.example.app\n",
			want: "at least one entry",
		},
		{
			name: "invalid product ID with hyphen",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
one_time_products:
  - id: bad-product
    localizations: { en-US: { title: A, description: B } }
    price: { currency: USD, amount: "1.99" }
`,
			want: "invalid product id",
		},
		{
			name: "duplicate product ID across OTP and subscription",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
one_time_products:
  - id: shared_id
    localizations: { en-US: { title: A, description: B } }
    price: { currency: USD, amount: "1.99" }
subscriptions:
  - id: shared_id
    localizations: { en-US: { title: A } }
    base_plans:
      - id: monthly
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
`,
			want: "duplicate product id",
		},
		{
			name: "missing localizations",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
one_time_products:
  - id: pro_unlock
    price: { currency: USD, amount: "1.99" }
`,
			want: "at least one localization",
		},
		{
			name: "duplicate mapped Play locale zh-Hans and zh-CN",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
one_time_products:
  - id: pro_unlock
    localizations:
      zh-Hans: { title: A, description: B }
      zh-CN: { title: C, description: D }
    price: { currency: USD, amount: "1.99" }
`,
			want: "duplicates",
		},
		{
			name: "subscription too many benefits and long description",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations:
      en-US:
        title: Pro
        description: "` + strings.Repeat("x", 81) + `"
        benefits: ["a", "b", "c", "d", "e"]
    base_plans:
      - id: monthly
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
`,
			want: "has 5 benefits (max 4)",
		},
		{
			name: "invalid base plan ID with underscore",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: monthly_plan
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
`,
			want: "invalid base_plan id",
		},
		{
			name: "invalid auto_renewing billing period",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: daily
        billing_period: P1D
        price: { currency: USD, amount: "4.99" }
`,
			want: "invalid auto_renewing billing_period",
		},
		{
			name: "grace_period plus account_hold_period out of range",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: monthly
        billing_period: P1M
        grace_period: P7D
        account_hold_period: P10D
        price: { currency: USD, amount: "4.99" }
`,
			want: "must be 30–60 days",
		},
		{
			name: "prepaid base plan with offers",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: pass-30d
        type: prepaid
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
        offers:
          - id: trial
            phases:
              - duration: P7D
                free: true
`,
			want: "prepaid base plans do not support subscription offers",
		},
		{
			name: "offer with invalid phase recurrence_count for free trial",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: monthly
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
        offers:
          - id: free-trial
            phases:
              - duration: P7D
                recurrence_count: 2
                free: true
`,
			want: "free trial phase recurrence_count must be 1",
		},
		{
			name: "offer with free trial as second phase",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: monthly
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
        offers:
          - id: bad-order
            phases:
              - duration: P1M
                recurrence_count: 1
                relative_discount: 0.5
              - duration: P7D
                free: true
`,
			want: "free trial phase must be the first phase",
		},
		{
			name: "offer with conflicting eligibility acquisition and upgrade",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: monthly
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
        offers:
          - id: bad-elig
            eligibility:
              acquisition: any_subscription
              upgrade:
                scope: this_subscription
            phases:
              - duration: P7D
                free: true
`,
			want: "cannot set both acquisition and upgrade",
		},
		{
			name: "upgrade offer with disallowed any_subscription scope",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: monthly
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
        offers:
          - id: bad-upgrade
            eligibility:
              upgrade:
                scope: any_subscription
            phases:
              - duration: P1M
                recurrence_count: 1
                relative_discount: 0.2
`,
			want: "upgrade scope must be this_subscription",
		},
		{
			name: "offer with too many phases",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
subscriptions:
  - id: pro_sub
    localizations: { en-US: { title: Pro } }
    base_plans:
      - id: monthly
        billing_period: P1M
        price: { currency: USD, amount: "4.99" }
        offers:
          - id: three-phases
            phases:
              - duration: P7D
                free: true
              - duration: P1M
                recurrence_count: 1
                relative_discount: 0.5
              - duration: P1M
                recurrence_count: 1
                relative_discount: 0.25
`,
			want: "has 3 phases (max 2)",
		},
		{
			name: "one-time product with both top-level price and purchase_options",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
one_time_products:
  - id: pack_1
    localizations: { en-US: { title: Pack, description: Desc } }
    price: { currency: USD, amount: "1.99" }
    purchase_options:
      - id: buy
        price: { currency: USD, amount: "1.99" }
`,
			want: "cannot set both top-level price/regional_prices and purchase_options",
		},
		{
			name: "pre_order offer missing release_time",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
one_time_products:
  - id: pack_1
    localizations: { en-US: { title: Pack, description: Desc } }
    purchase_options:
      - id: buy
        price: { currency: USD, amount: "9.99" }
        offers:
          - id: preorder-1
            type: pre_order
            start_time: "2026-12-01T00:00:00Z"
            end_time: "2026-12-10T00:00:00Z"
            price_change_behavior: two_point_lowest
            no_override: true
`,
			want: "pre_order offer requires start_time, end_time and release_time",
		},
		{
			name: "invalid money amount",
			yaml: `version: 1
google_play: { package_name: dev.example.app }
one_time_products:
  - id: pack_1
    localizations: { en-US: { title: Pack, description: Desc } }
    price: { currency: USD, amount: "-4.99" }
`,
			want: "must be non-negative",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{"products.yaml": tc.yaml})
			_, err := publishPlayProducts(t.Context(), filepath.Join(dir, "products.yaml"), nil, "", false, client)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err=%v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestPlayProductsPublishContextIntegration(t *testing.T) {
	t.Run("standalone -products defaults to Play and skips missing listing.yaml", func(t *testing.T) {
		root := t.TempDir()
		writeFiles(t, root, map[string]string{
			"nsgo.yaml":           "name: Orbit\nid: dev.example.orbit\nversion: 1.0.0\n",
			"store/products.yaml": sampleCatalogYAML,
		})
		fake, client := newFakePlayMonetizationServer(t, "dev.example.orbit")
		err := publishWithContext(t.Context(), publishOptions{
			products:         "store/products.yaml",
			googlePlayClient: client,
		}, root)
		if err != nil {
			t.Fatalf("publishWithContext failed: %v", err)
		}
		if _, ok := fake.oneTimeProducts["pro_unlock"]; !ok {
			t.Fatal("pro_unlock not created")
		}
		if _, ok := fake.subscriptions["pro_membership"]; !ok {
			t.Fatal("pro_membership not created")
		}
	})

	t.Run("-products rejected for -store microsoft", func(t *testing.T) {
		root := t.TempDir()
		err := publishWithContext(t.Context(), publishOptions{
			store:    "microsoft",
			products: "store/products.yaml",
		}, root)
		if err == nil || !strings.Contains(err.Error(), "-products requires App Store Connect") {
			t.Fatalf("got %v, want store-target error", err)
		}
	})

	t.Run("invalid products.yaml beside listing.yaml aborts before any listing request", func(t *testing.T) {
		root := writeValidTwoLanguageListings(t, t.TempDir())
		writeFiles(t, root, map[string]string{
			"store/products.yaml": "version: 1\ngoogle_play: { package_name: dev.example.orbit }\nsubscriptions:\n  - id: bad_sub\n    localizations: { en-US: { title: Bad } }\n    base_plans:\n      - id: bad_plan\n        billing_period: P99D\n        price: { currency: USD, amount: \"1.99\" }\n",
		})
		forbidSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("unexpected HTTP request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer forbidSrv.Close()
		err := publishWithContext(t.Context(), publishOptions{
			store:            "play",
			googlePlayClient: &googlePlayClient{baseURL: forbidSrv.URL, httpClient: forbidSrv.Client()},
		}, root)
		if err == nil || !strings.Contains(err.Error(), "Google Play products validation failed") {
			t.Fatalf("got %v, want products validation error", err)
		}
	})

	t.Run("rent option, pre_order offer, absolute_discount and paginated offers", func(t *testing.T) {
		root := t.TempDir()
		writeFiles(t, root, map[string]string{
			"nsgo.yaml": "name: Orbit\nid: dev.example.orbit\nversion: 1.0.0\n",
			"store/products.yaml": `version: 1
google_play:
  package_name: dev.example.orbit
one_time_products:
  - id: movie_pass
    localizations:
      en-US:
        title: Movie Rental
        description: Watch for 48 hours.
    purchase_options:
      - id: rent-48h
        rent:
          rental_period: P7D
          expiration_period: PT48H
        price:
          currency: USD
          amount: "3.99"
        offers:
          - id: early-bird
            type: pre_order
            start_time: "2026-12-01T00:00:00Z"
            end_time: "2026-12-10T00:00:00Z"
            release_time: "2026-12-15T00:00:00Z"
            price_change_behavior: two_point_lowest
            absolute_discount:
              currency: USD
              amount: "1.00"
          - id: reward-offer
            type: game_reward
            redemption_limit: 5
            relative_discount: 0.5
`,
		})
		fake, client := newFakePlayMonetizationServer(t, "dev.example.orbit")
		fake.pageLimit = 1 // force multi-page offer listing on second run

		if err := publishWithContext(t.Context(), publishOptions{
			store:            "play",
			googlePlayClient: client,
		}, root); err != nil {
			t.Fatalf("first run failed: %v", err)
		}
		otp := fake.oneTimeProducts["movie_pass"]
		if len(otp.PurchaseOptions) != 1 || otp.PurchaseOptions[0].RentOption == nil || otp.PurchaseOptions[0].RentOption.ExpirationPeriod != "PT48H" {
			t.Fatalf("unexpected rent option: %+v", otp.PurchaseOptions)
		}
		eb := fake.oneTimeOffers["movie_pass/rent-48h"]["early-bird"]
		if eb.PreOrderOffer == nil || eb.PreOrderOffer.PriceChangeBehavior != "PRE_ORDER_PRICE_CHANGE_BEHAVIOR_TWO_POINT_LOWEST" || eb.State != "ACTIVE" {
			t.Fatalf("unexpected pre_order offer: %+v", eb)
		}
		rw := fake.oneTimeOffers["movie_pass/rent-48h"]["reward-offer"]
		if rw.GameRewardOffer == nil || rw.GameRewardOffer.RedemptionLimit != "5" || rw.State != "ACTIVE" {
			t.Fatalf("unexpected game_reward offer: %+v", rw)
		}

		// Second run exercises paginated offer listing (pageLimit=1) and must perform 0 mutations.
		fake.resetRequests()
		if err := publishWithContext(t.Context(), publishOptions{
			store:            "play",
			googlePlayClient: client,
		}, root); err != nil {
			t.Fatalf("second run failed: %v", err)
		}
		if fake.mutationCount() != 0 {
			t.Fatalf("second run with paginated offers sent %d mutations, want 0", fake.mutationCount())
		}
	})
}

func TestPlayProductsShorthandPrepaidInstallmentsAndUpgradeOffer(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"nsgo.yaml": "name: Orbit\nid: dev.example.orbit\nversion: 1.0.0\n",
		"store/products.yaml": `version: 1
google_play:
  package_name: dev.example.orbit
one_time_products:
  - id: coins_100
    type: consumable
    localizations:
      en-US:
        title: 100 Coins
        description: Spend coins in the shop.
    price:
      currency: USD
      amount: "1.99"
subscriptions:
  - id: plus_membership
    localizations:
      en-US:
        title: Plus Membership
        description: Flexible access plans.
    base_plans:
      - id: pass-30d
        type: prepaid
        billing_period: P1M
        time_extension: active
        price:
          currency: USD
          amount: "5.99"
      - id: annual-installments
        type: installments
        billing_period: P1M
        committed_payments_count: 12
        renewal_type: renews_without_commitment
        price:
          currency: USD
          amount: "7.99"
        offers:
          - id: upgrade-intro
            eligibility:
              upgrade:
                scope: this_subscription
                billing_period: P1M
                once_per_user: true
            phases:
              - duration: P1M
                recurrence_count: 2
                price:
                  currency: USD
                  amount: "3.99"
`,
	})
	fake, client := newFakePlayMonetizationServer(t, "dev.example.orbit")
	if err := publishWithContext(t.Context(), publishOptions{
		store:            "play",
		googlePlayClient: client,
	}, root); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	coins := fake.oneTimeProducts["coins_100"]
	if len(coins.PurchaseOptions) != 1 || coins.PurchaseOptions[0].PurchaseOptionID != "default" ||
		coins.PurchaseOptions[0].BuyOption == nil || !coins.PurchaseOptions[0].BuyOption.MultiQuantityEnabled ||
		coins.PurchaseOptions[0].State != "ACTIVE" {
		t.Fatalf("unexpected synthesized consumable purchase option: %+v", coins.PurchaseOptions)
	}

	sub := fake.subscriptions["plus_membership"]
	if len(sub.BasePlans) != 2 {
		t.Fatalf("got %d base plans, want 2", len(sub.BasePlans))
	}
	var prepaid, inst *playBasePlan
	for i := range sub.BasePlans {
		switch sub.BasePlans[i].BasePlanID {
		case "pass-30d":
			prepaid = &sub.BasePlans[i]
		case "annual-installments":
			inst = &sub.BasePlans[i]
		}
	}
	if prepaid == nil || prepaid.PrepaidBasePlanType == nil || prepaid.PrepaidBasePlanType.TimeExtension != "TIME_EXTENSION_ACTIVE" || prepaid.State != "ACTIVE" {
		t.Fatalf("unexpected prepaid base plan: %+v", prepaid)
	}
	if inst == nil || inst.InstallmentsBasePlanType == nil || inst.InstallmentsBasePlanType.CommittedPaymentsCount != 12 ||
		inst.InstallmentsBasePlanType.RenewalType != "RENEWAL_TYPE_RENEWS_WITHOUT_COMMITMENT" || inst.State != "ACTIVE" {
		t.Fatalf("unexpected installments base plan: %+v", inst)
	}
	upOffer := fake.subOffers["plus_membership/annual-installments"]["upgrade-intro"]
	if upOffer.State != "ACTIVE" || upOffer.Targeting == nil || upOffer.Targeting.UpgradeRule == nil ||
		!upOffer.Targeting.UpgradeRule.OncePerUser || upOffer.Targeting.UpgradeRule.Scope.ThisSubscription == nil ||
		len(upOffer.Phases) != 1 || upOffer.Phases[0].RecurrenceCount != 2 {
		t.Fatalf("unexpected upgrade offer: %+v", upOffer)
	}

	// Second run must perform 0 mutations.
	fake.resetRequests()
	if err := publishWithContext(t.Context(), publishOptions{
		store:            "play",
		googlePlayClient: client,
	}, root); err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if fake.mutationCount() != 0 {
		t.Fatalf("second run sent %d mutations, want 0", fake.mutationCount())
	}
}

func TestPlayProductsAPIErrorSurfacesDetails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		writePlayJSONError(w, http.StatusForbidden, "PERMISSION_DENIED", "caller lacks monetization permission")
	}))
	defer srv.Close()
	client := &googlePlayClient{baseURL: srv.URL, httpClient: srv.Client()}

	root := t.TempDir()
	writeFiles(t, root, map[string]string{"store/products.yaml": sampleCatalogYAML})
	_, err := publishPlayProducts(t.Context(), filepath.Join(root, "store", "products.yaml"), nil, "", false, client)
	if err == nil || !strings.Contains(err.Error(), "caller lacks monetization permission") {
		t.Fatalf("got %v, want permission denied detail", err)
	}
}
