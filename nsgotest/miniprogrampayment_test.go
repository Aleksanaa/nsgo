package nsgotest_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/miniprogram"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMiniProgramPaymentSuccessAndRecording(t *testing.T) {
	t.Parallel()
	status := ""
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state := core.NewSignal(cx, "idle")
		return core.View{
			Children: []core.Node{
				core.Text{TestID: "status", ContentFunc: func() string { return state.Get() }},
				core.View{
					TestID:   "buy",
					Role:     core.RoleButton,
					Children: []core.Node{core.Text{Content: "Buy"}},
					OnPress: func(core.PressEvent) {
						params := map[string]any{
							"mode":         "game",
							"offerId":      "1450000001",
							"currencyType": "CNY",
							"buyQuantity":  100,
							"outTradeNo":   "trade-42",
						}
						miniprogram.RequestPayment(cx, miniprogram.Payment{Params: params, Item: true}, func(err error) {
							if err == nil {
								status = "paid"
								state.Set("paid")
							} else {
								status = err.Error()
								state.Set("error")
							}
						})
						// Mutating the caller's map after RequestPayment must not corrupt the recorded request.
						params["outTradeNo"] = "mutated"
					},
				},
			},
		}
	}, nsgotest.Environment(core.Environment{MiniProgramAPIs: core.MiniProgramPayment}))

	app.MiniProgramPayment = func(p miniprogram.Payment) error {
		if !p.Item || p.Params["buyQuantity"] != 100 || p.Params["outTradeNo"] != "trade-42" {
			t.Errorf("unexpected payment passed to hook: %+v", p)
		}
		// Mutating the hook argument must not corrupt app.MiniProgramPayments.
		p.Params["outTradeNo"] = "hook-mutated"
		return nil
	}

	app.Press("id:buy")
	app.Find("text:paid")
	if status != "paid" {
		t.Fatalf("status = %q, want paid", status)
	}
	if len(app.MiniProgramPayments) != 1 {
		t.Fatalf("recorded payments = %d, want 1", len(app.MiniProgramPayments))
	}
	got := app.MiniProgramPayments[0]
	if !got.Item || got.Params["offerId"] != "1450000001" || got.Params["buyQuantity"] != 100 || got.Params["outTradeNo"] != "trade-42" {
		t.Fatalf("recorded payment = %+v", got)
	}
}

func TestMiniProgramPaymentErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		hookErr  error
		checkErr func(t *testing.T, err error)
	}{
		{
			name:    "cancel via miniprogram.ErrCancelled",
			hookErr: miniprogram.ErrCancelled,
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, core.PurchaseCancelled) || !errors.Is(err, miniprogram.ErrCancelled) {
					t.Fatalf("got %v, want PurchaseCancelled + ErrCancelled", err)
				}
			},
		},
		{
			name:    "cancel via core.PurchaseCancelled",
			hookErr: core.PurchaseCancelled,
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, core.PurchaseCancelled) || !errors.Is(err, miniprogram.ErrCancelled) {
					t.Fatalf("got %v, want PurchaseCancelled + ErrCancelled", err)
				}
			},
		},
		{
			name:    "spend cap host error -15009",
			hookErr: &miniprogram.HostError{API: "requestMidasPayment", Code: -15009, Message: "spend cap reached"},
			checkErr: func(t *testing.T, err error) {
				he, ok := errors.AsType[*miniprogram.HostError](err)
				if !errors.Is(err, core.PurchaseFailed) || !ok {
					t.Fatalf("got %v, want PurchaseFailed wrapping *HostError", err)
				}
				if he.API != "requestMidasPayment" || he.Code != -15009 || he.Message != "spend cap reached" {
					t.Fatalf("HostError = %+v, want -15009", he)
				}
			},
		},
		{
			name:    "pre-wrapped PurchaseFailed host error",
			hookErr: fmt.Errorf("%w: %w", core.PurchaseFailed, &miniprogram.HostError{API: "requestGamePayment", Code: -15001, Message: "failed"}),
			checkErr: func(t *testing.T, err error) {
				if he, ok := errors.AsType[*miniprogram.HostError](err); !errors.Is(err, core.PurchaseFailed) || !ok || he.Code != -15001 || he.API != "requestGamePayment" {
					t.Fatalf("got %v, want PurchaseFailed wrapping -15001 HostError", err)
				}
			},
		},
		{
			name:    "unavailable via miniprogram.ErrUnsupported",
			hookErr: miniprogram.ErrUnsupported,
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, core.PurchasesUnavailable) || !errors.Is(err, miniprogram.ErrUnsupported) || !errors.Is(err, errors.ErrUnsupported) {
					t.Fatalf("got %v, want PurchasesUnavailable + ErrUnsupported", err)
				}
			},
		},
		{
			name:    "unavailable via core.PurchasesUnavailable",
			hookErr: core.PurchasesUnavailable,
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, core.PurchasesUnavailable) || !errors.Is(err, miniprogram.ErrUnsupported) || !errors.Is(err, errors.ErrUnsupported) {
					t.Fatalf("got %v, want PurchasesUnavailable + ErrUnsupported", err)
				}
			},
		},
		{
			name:    "plain error wrapped in PurchaseFailed",
			hookErr: errors.New("gateway down"),
			checkErr: func(t *testing.T, err error) {
				if !errors.Is(err, core.PurchaseFailed) || err.Error() == "" {
					t.Fatalf("got %v, want PurchaseFailed", err)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var scope *core.Scope
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				scope = cx
				return core.View{}
			}, nsgotest.Environment(core.Environment{MiniProgramAPIs: core.MiniProgramPayment}))
			app.MiniProgramPayment = func(miniprogram.Payment) error { return tc.hookErr }

			calls := 0
			var got error
			miniprogram.RequestPayment(scope, miniprogram.Payment{Params: map[string]any{"buyQuantity": 10}}, func(err error) {
				calls++
				got = err
			})
			app.Settle()

			if calls != 1 || len(app.MiniProgramPayments) != 1 {
				t.Fatalf("calls=%d recorded=%d, want 1/1", calls, len(app.MiniProgramPayments))
			}
			tc.checkErr(t, got)
		})
	}
}

func TestMiniProgramPaymentUnavailableWithoutHookOrCapability(t *testing.T) {
	t.Parallel()

	t.Run("nil hook records request and answers unavailable", func(t *testing.T) {
		t.Parallel()
		var scope *core.Scope
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			scope = cx
			return core.View{}
		}, nsgotest.Environment(core.Environment{MiniProgramAPIs: core.MiniProgramPayment}))

		calls := 0
		var got error
		miniprogram.RequestPayment(scope, miniprogram.Payment{Params: map[string]any{"buyQuantity": 5}}, func(err error) {
			calls++
			got = err
		})
		app.Settle()

		if calls != 1 || !errors.Is(got, core.PurchasesUnavailable) || !errors.Is(got, miniprogram.ErrUnsupported) {
			t.Fatalf("calls=%d err=%v, want 1 / PurchasesUnavailable + ErrUnsupported", calls, got)
		}
		if len(app.MiniProgramPayments) != 1 || app.MiniProgramPayments[0].Params["buyQuantity"] != 5 {
			t.Fatalf("recorded = %+v", app.MiniProgramPayments)
		}
		// Nil callback still records without panicking.
		miniprogram.RequestPayment(scope, miniprogram.Payment{Params: map[string]any{"buyQuantity": 7}}, nil)
		app.Settle()
		if len(app.MiniProgramPayments) != 2 {
			t.Fatalf("recorded after nil callback = %d, want 2", len(app.MiniProgramPayments))
		}
	})

	t.Run("missing MiniProgramPayment capability skips hook and does not record", func(t *testing.T) {
		t.Parallel()
		var scope *core.Scope
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			scope = cx
			return core.View{}
		})
		hookCalled := false
		app.MiniProgramPayment = func(miniprogram.Payment) error {
			hookCalled = true
			return nil
		}

		calls := 0
		var got error
		miniprogram.RequestPayment(scope, miniprogram.Payment{Params: map[string]any{"buyQuantity": 10}}, func(err error) {
			calls++
			got = err
		})
		app.Settle()

		if hookCalled || len(app.MiniProgramPayments) != 0 {
			t.Fatalf("hookCalled=%v recorded=%d, want false/0", hookCalled, len(app.MiniProgramPayments))
		}
		if calls != 1 || !errors.Is(got, core.PurchasesUnavailable) || !errors.Is(got, miniprogram.ErrUnsupported) {
			t.Fatalf("calls=%d err=%v, want 1 / PurchasesUnavailable + ErrUnsupported", calls, got)
		}
	})
}

func TestMiniProgramPaymentIsolatedPerAppAndStartApp(t *testing.T) {
	t.Parallel()
	var scopeA, scopeB *core.Scope
	appA := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scopeA = cx
		return core.View{}
	}, nsgotest.Environment(core.Environment{MiniProgramAPIs: core.MiniProgramPayment}))
	appB := nsgotest.StartApp(t, func(app *core.Scope) {
		scopeB = app
		app.SetMainView(func(*core.Scope) core.Node { return core.View{} })
	}, nsgotest.Environment(core.Environment{MiniProgramAPIs: core.MiniProgramPayment}))

	appA.MiniProgramPayment = func(miniprogram.Payment) error { return nil }
	appB.MiniProgramPayment = func(miniprogram.Payment) error { return miniprogram.ErrCancelled }

	var errA, errB error
	miniprogram.RequestPayment(scopeA, miniprogram.Payment{Params: map[string]any{"order": "a"}}, func(err error) { errA = err })
	miniprogram.RequestPayment(scopeB, miniprogram.Payment{Params: map[string]any{"order": "b"}}, func(err error) { errB = err })
	appA.Settle()
	appB.Settle()

	if errA != nil || len(appA.MiniProgramPayments) != 1 || appA.MiniProgramPayments[0].Params["order"] != "a" {
		t.Fatalf("appA: err=%v recorded=%+v", errA, appA.MiniProgramPayments)
	}
	if !errors.Is(errB, core.PurchaseCancelled) || !errors.Is(errB, miniprogram.ErrCancelled) || len(appB.MiniProgramPayments) != 1 || appB.MiniProgramPayments[0].Params["order"] != "b" {
		t.Fatalf("appB: err=%v recorded=%+v", errB, appB.MiniProgramPayments)
	}
}
