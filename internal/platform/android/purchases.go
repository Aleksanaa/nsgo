package android

import (
	"encoding/json"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type purchaseWireRequest struct {
	Surface      uint32             `json:"surface"`
	Count        uint32             `json:"count"`
	Command      string             `json:"command"`
	IDs          []string           `json:"ids,omitempty"`
	Product      string             `json:"product,omitempty"`
	AccountToken string             `json:"accountToken,omitempty"`
	Quantity     int                `json:"quantity,omitempty"`
	Offer        *purchaseWireOffer `json:"offer,omitempty"`
	Transaction  string             `json:"transaction,omitempty"`
}

type purchaseWireOffer struct {
	ID        string `json:"id"`
	KeyID     string `json:"keyID"`
	Nonce     string `json:"nonce"`
	Signature []byte `json:"signature,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

type purchaseWireReply struct {
	Surface      uint32                    `json:"surface,omitempty"`
	Count        uint32                    `json:"count,omitempty"`
	Update       bool                      `json:"update,omitempty"`
	Error        string                    `json:"error,omitempty"`
	Message      string                    `json:"message,omitempty"`
	Products     []driver.Product          `json:"products,omitempty"`
	Transaction  *purchaseWireTransaction  `json:"transaction,omitempty"`
	Transactions []purchaseWireTransaction `json:"transactions,omitempty"`
	RefundStatus string                    `json:"refundStatus,omitempty"`
}

type purchaseWireTransaction struct {
	ID           string `json:"id"`
	OriginalID   string `json:"originalID,omitempty"`
	ProductID    string `json:"productID"`
	ProductType  string `json:"productType"`
	PurchaseDate int64  `json:"purchaseDate,omitempty"`
	Expiration   *int64 `json:"expirationDate,omitempty"`
	Revocation   *int64 `json:"revocationDate,omitempty"`
	Quantity     int    `json:"quantity,omitempty"`
	AccountToken string `json:"accountToken,omitempty"`
	FamilyShared bool   `json:"familyShared,omitempty"`
	Upgraded     bool   `json:"upgraded,omitempty"`
	Environment  string `json:"environment,omitempty"`
	Signed       string `json:"signed,omitempty"`
	Verified     bool   `json:"verified,omitempty"`
}

func encodePurchaseRequest(surfaceID, count uint32, r *driver.PurchaseRequest) ([]byte, error) {
	req := purchaseWireRequest{
		Surface:      surfaceID,
		Count:        count,
		Command:      r.Command.String(),
		IDs:          r.IDs,
		Product:      r.Product,
		AccountToken: r.AccountToken,
		Quantity:     r.Quantity,
		Transaction:  r.Transaction,
	}
	if o := r.Offer; o != nil {
		req.Offer = &purchaseWireOffer{
			ID:        o.ID,
			KeyID:     o.KeyID,
			Nonce:     o.Nonce,
			Signature: o.Signature,
			Timestamp: o.Timestamp,
		}
	}
	return json.Marshal(req)
}

func decodePurchaseReply(payload []byte) (uint32, driver.Event, bool) {
	var r purchaseWireReply
	if err := json.Unmarshal(payload, &r); err != nil {
		return 0, driver.Event{}, false
	}
	if r.Update {
		if r.Transaction == nil {
			return 0, driver.Event{}, false
		}
		return 0, driver.Event{Kind: driver.EventPurchaseUpdate, Data: r.Transaction.driver()}, true
	}
	ans := &driver.PurchaseAnswer{
		Error:        r.Error,
		Message:      r.Message,
		Products:     r.Products,
		RefundStatus: r.RefundStatus,
	}
	if r.Transaction != nil {
		ans.Transaction = r.Transaction.driver()
	}
	if len(r.Transactions) > 0 {
		ans.Transactions = make([]driver.Transaction, 0, len(r.Transactions))
		for i := range r.Transactions {
			ans.Transactions = append(ans.Transactions, *r.Transactions[i].driver())
		}
	}
	return r.Surface, driver.Event{Kind: driver.EventPurchase, Count: r.Count, Data: ans}, true
}

func (t *purchaseWireTransaction) driver() *driver.Transaction {
	return &driver.Transaction{
		ID:             t.ID,
		OriginalID:     t.OriginalID,
		ProductID:      t.ProductID,
		ProductType:    driver.ProductType(t.ProductType),
		PurchaseDate:   unixMilliValue(t.PurchaseDate),
		ExpirationDate: unixMilliPtr(t.Expiration),
		RevocationDate: unixMilliPtr(t.Revocation),
		Quantity:       t.Quantity,
		AccountToken:   t.AccountToken,
		FamilyShared:   t.FamilyShared,
		Upgraded:       t.Upgraded,
		Environment:    t.Environment,
		Signed:         t.Signed,
		Verified:       t.Verified,
	}
}

func unixMilliValue(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

func unixMilliPtr(ms *int64) time.Time {
	if ms == nil || *ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(*ms)
}
