//go:build android || nsgoandroidhost

package android

import "github.com/nsgo-dev/nsgo/internal/driver"

func (s *surface) purchase(surfaceID, count uint32, req *driver.PurchaseRequest) {
	if !s.purchasesCap.Load() || req == nil {
		s.dispatchTo(surfaceID, driver.Event{
			Kind:  driver.EventPurchase,
			Count: count,
			Data:  &driver.PurchaseAnswer{Error: driver.PurchasesUnavailable},
		})
		return
	}
	data, err := encodePurchaseRequest(surfaceID, count, req)
	if err != nil {
		s.dispatchTo(surfaceID, driver.Event{
			Kind:  driver.EventPurchase,
			Count: count,
			Data:  &driver.PurchaseAnswer{Error: driver.PurchaseFailed, Message: err.Error()},
		})
		return
	}
	if err := s.sendExtended(extPurchase, func(w *writer) { w.buf = append(w.buf, data...) }); err != nil {
		s.dispatchTo(surfaceID, driver.Event{
			Kind:  driver.EventPurchase,
			Count: count,
			Data:  &driver.PurchaseAnswer{Error: driver.PurchasesUnavailable},
		})
	}
}

func (s *surface) purchaseReply(payload []byte) {
	if surfaceID, ev, ok := decodePurchaseReply(payload); ok {
		s.dispatchTo(surfaceID, ev)
	}
}
