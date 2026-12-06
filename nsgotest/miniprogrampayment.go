package nsgotest

import (
	"errors"
	"maps"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/miniprogram"
)

func (a *App) requestMiniProgramPayment(p miniprogram.Payment) error {
	a.MiniProgramPayments = append(a.MiniProgramPayments, miniprogram.Payment{
		Params: maps.Clone(p.Params),
		Item:   p.Item,
	})
	if a.MiniProgramPayment == nil {
		return errors.Join(core.PurchasesUnavailable, miniprogram.ErrUnsupported)
	}
	return a.MiniProgramPayment(miniprogram.Payment{
		Params: maps.Clone(p.Params),
		Item:   p.Item,
	})
}
