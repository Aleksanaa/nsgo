package miniprogram_test

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/miniprogram"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// MenuButton reads the environment's capsule tracked: a binding that reads it runs again when the host reports another frame, as after the screen turns, and none is the zero Bounds.
func TestMenuButtonFollowsTheEnvironment(t *testing.T) {
	var seen []core.Bounds
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() { seen = append(seen, miniprogram.MenuButton(cx)) })
		return core.View{}
	}, nsgotest.Environment(core.Environment{PixelRatio: 2}))
	capsule := core.Bounds{Origin: core.Point{X: 281, Y: 48}, Size: core.Size{Width: 87, Height: 32}}
	app.SetEnvironment(core.Environment{PixelRatio: 2, MenuButton: capsule})
	app.Settle()
	if want := []core.Bounds{{}, capsule}; len(seen) != 2 || seen[0] != want[0] || seen[1] != want[1] {
		t.Fatalf("MenuButton read %+v, want %+v", seen, want)
	}
}

// External packages using nsgotest can drive miniprogram.RequestPayment directly without custom wrapper callbacks.
func TestRequestPaymentExternalPackageHook(t *testing.T) {
	t.Parallel()
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, nsgotest.Environment(core.Environment{MiniProgramAPIs: core.MiniProgramPayment}))

	app.MiniProgramPayment = func(p miniprogram.Payment) error {
		if p.Item {
			return &miniprogram.HostError{API: "requestMidasPaymentGameItem", Code: -15009, Message: "spend cap reached"}
		}
		return nil
	}

	var results []error
	miniprogram.RequestPayment(scope, miniprogram.Payment{
		Params: map[string]any{"buyQuantity": 60, "outTradeNo": "order-1"},
	}, func(err error) { results = append(results, err) })
	miniprogram.RequestPayment(scope, miniprogram.Payment{
		Params: map[string]any{"signData": `{"offerId":"123"}`},
		Item:   true,
	}, func(err error) { results = append(results, err) })
	app.Settle()

	if len(app.MiniProgramPayments) != 2 {
		t.Fatalf("recorded payments = %d, want 2", len(app.MiniProgramPayments))
	}
	if app.MiniProgramPayments[0].Item || app.MiniProgramPayments[0].Params["outTradeNo"] != "order-1" {
		t.Fatalf("first payment = %+v", app.MiniProgramPayments[0])
	}
	if !app.MiniProgramPayments[1].Item || app.MiniProgramPayments[1].Params["signData"] != `{"offerId":"123"}` {
		t.Fatalf("second payment = %+v", app.MiniProgramPayments[1])
	}
	if len(results) != 2 || results[0] != nil {
		t.Fatalf("results = %v", results)
	}
	if he, ok := errors.AsType[*miniprogram.HostError](results[1]); !errors.Is(results[1], core.PurchaseFailed) || !ok || he.Code != -15009 || he.API != "requestMidasPaymentGameItem" {
		t.Fatalf("second result = %v, want PurchaseFailed wrapping -15009 HostError", results[1])
	}
}
