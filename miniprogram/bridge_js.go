//go:build js && wasm

package miniprogram

import (
	"fmt"
	"maps"
	"slices"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/core"
)

// jsHost is host over the runtime's nsgoMP.host (cmd/nsgo/miniprogram/common/nsgo/host.js), whose answers take one shape on every platform: a failure is { code, message } with cancelled or unsupported where it says so.
type jsHost struct{ v js.Value }

// callback is a function the host calls once, released after it does.
func callback(fn func(args []js.Value)) js.Func {
	var f js.Func
	f = js.FuncOf(func(_ js.Value, args []js.Value) any {
		f.Release()
		fn(args)
		return nil
	})
	return f
}

// arg is args[i], undefined past its end.
func arg(args []js.Value, i int) js.Value {
	if i < len(args) {
		return args[i]
	}
	return js.Undefined()
}

// str is v as a string, "" when it is none.
func str(v js.Value) string {
	if v.Type() == js.TypeString {
		return v.String()
	}
	return ""
}

// hostFailure is the HostError of api for a host's { code, message }, nil when there is none.
func hostFailure(api string, e js.Value) *HostError {
	if e.Type() != js.TypeObject {
		return nil
	}
	code := 0
	if c := e.Get("code"); c.Type() == js.TypeNumber {
		code = c.Int()
	}
	msg := str(e.Get("message"))
	if msg == "" {
		msg = "failed"
	}
	return &HostError{API: api, Code: code, Message: msg}
}

// errorOf is the error a host's answer e gives for api: nil, ErrCancelled wrapping the HostError for a cancellation, else the HostError.
func errorOf(api string, e js.Value) error {
	he := hostFailure(api, e)
	if he == nil {
		return nil
	}
	if e.Get("cancelled").Truthy() {
		return fmt.Errorf("%w: %w", ErrCancelled, he)
	}
	return he
}

// launchOf reads host.js's launch options.
func launchOf(v js.Value) Launch {
	if v.Type() != js.TypeObject {
		return Launch{}
	}
	l := Launch{Scene: str(v.Get("scene")), ShareTicket: str(v.Get("shareTicket")), Path: str(v.Get("path")),
		Referrer: Referrer{AppID: str(v.Get("referrerAppId")), ExtraData: str(v.Get("referrerData"))}}
	if q := v.Get("query"); q.Type() == js.TypeObject {
		for i := range q.Length() {
			kv := q.Index(i)
			if l.Query == nil {
				l.Query = map[string]string{}
			}
			l.Query[str(kv.Index(0))] = str(kv.Index(1))
		}
	}
	return l
}

func (h jsHost) launch() Launch { return launchOf(h.v.Call("launch")) }

func (h jsHost) onShow(fn func(Launch)) func() {
	f := js.FuncOf(func(_ js.Value, args []js.Value) any {
		fn(launchOf(arg(args, 0)))
		return nil
	})
	off := h.v.Call("onShow", f)
	return func() {
		if off.Type() == js.TypeFunction {
			off.Invoke()
		}
		f.Release()
	}
}

// card is c as host.js reads a share card.
func card(c ShareCard) map[string]any {
	return map[string]any{"title": c.Title, "imageUrl": c.ImageURL, "templateId": c.TemplateID, "query": c.Query}
}

func (h jsHost) share(c ShareCard, done func(error)) {
	h.v.Call("share", card(c), callback(func(args []js.Value) { done(errorOf("shareAppMessage", arg(args, 0))) }))
}

func (h jsHost) setShareCard(c *ShareCard) {
	if c == nil {
		h.v.Call("setShareCard", js.Null())
		return
	}
	h.v.Call("setShareCard", card(*c))
}

func (h jsHost) showShareMenu(withShareTicket bool, done func(error)) {
	h.v.Call("showShareMenu", withShareTicket, callback(func(args []js.Value) { done(errorOf("showShareMenu", arg(args, 0))) }))
}

func (h jsHost) shareInfo(ticket string, done func(ShareInfo, error)) {
	h.v.Call("shareInfo", ticket, callback(func(args []js.Value) {
		if err := errorOf("getShareInfo", arg(args, 0)); err != nil {
			done(ShareInfo{}, err)
			return
		}
		r := arg(args, 1)
		if r.Type() != js.TypeObject {
			done(ShareInfo{}, &HostError{API: "getShareInfo", Message: "no share info"})
			return
		}
		done(ShareInfo{EncryptedData: str(r.Get("encryptedData")), IV: str(r.Get("iv")), CloudID: str(r.Get("cloudID"))}, nil)
	}))
}

func (h jsHost) setCloudStorage(kv map[string]string, done func(error)) {
	pairs := make([]any, 0, len(kv))
	for _, k := range slices.Sorted(maps.Keys(kv)) {
		pairs = append(pairs, []any{k, kv[k]})
	}
	h.v.Call("setCloudStorage", pairs, callback(func(args []js.Value) { done(errorOf("setUserCloudStorage", arg(args, 0))) }))
}

func (h jsHost) ranking(r Ranking, ratio float64) {
	h.v.Call("ranking", map[string]any{"key": r.Key, "ticket": r.ShareTicket, "width": int(float64(r.Width)*ratio + 0.5),
		"height": int(float64(r.Height)*ratio + 0.5), "ratio": ratio, "dark": r.Dark})
}

func (h jsHost) ad(kind adKind, unitID string, frame BannerFrame, ev adEvents) (made hostAd, err error) {
	var funcs []js.Func
	fn := func(f func(args []js.Value)) js.Func {
		jf := js.FuncOf(func(_ js.Value, args []js.Value) any {
			f(args)
			return nil
		})
		funcs = append(funcs, jf)
		return jf
	}
	api := map[adKind]string{adRewarded: "createRewardedVideoAd", adInterstitial: "createInterstitialAd", adBanner: "createBannerAd"}[kind]
	events := map[string]any{
		"load":  fn(func([]js.Value) { ev.load() }),
		"close": fn(func(args []js.Value) { ev.close(arg(args, 0).Truthy()) }),
		"error": fn(func(args []js.Value) {
			if he := hostFailure(api, arg(args, 0)); he != nil {
				ev.error(he)
			}
		}),
		"resize": fn(func(args []js.Value) {
			ev.resize(core.Points(arg(args, 0).Float()), core.Points(arg(args, 1).Float()))
		}),
	}
	release := func() {
		for _, f := range funcs {
			f.Release()
		}
	}
	defer func() {
		if r := recover(); r != nil {
			release()
			made, err = nil, &HostError{API: api, Message: fmt.Sprint(r)}
		}
	}()
	style := map[string]any{"left": float64(frame.Left), "top": float64(frame.Top), "width": float64(frame.Width)}
	v := h.v.Call("ad", string(kind), unitID, style, events)
	return &jsAd{v: v, api: api, release: release}, nil
}

// jsAd is host.js's ad.
type jsAd struct {
	v       js.Value
	api     string
	release func()
}

func (a *jsAd) load(done func(error)) {
	a.v.Call("load", callback(func(args []js.Value) { done(errorOf(a.api, arg(args, 0))) }))
}

func (a *jsAd) show(done func(error)) {
	a.v.Call("show", callback(func(args []js.Value) { done(errorOf(a.api, arg(args, 0))) }))
}

func (a *jsAd) hide() { a.v.Call("hide") }

func (a *jsAd) destroy() {
	a.v.Call("destroy")
	a.release()
}

func (h jsHost) pay(p Payment, done func(error)) {
	params := map[string]any{}
	maps.Copy(params, p.Params)
	h.v.Call("pay", p.Item, params, callback(func(args []js.Value) {
		e := arg(args, 0)
		he := hostFailure("payment", e)
		if he == nil {
			done(nil)
			return
		}
		done(paymentError(he.API, he.Code, he.Message, e.Get("cancelled").Truthy(), e.Get("unsupported").Truthy()))
	}))
}

func (h jsHost) subscribe(templateIDs []string, done func(map[string]SubscribeStatus, error)) {
	ids := make([]any, len(templateIDs))
	for i, id := range templateIDs {
		ids[i] = id
	}
	h.v.Call("subscribe", ids, callback(func(args []js.Value) {
		if err := errorOf("requestSubscribeMessage", arg(args, 0)); err != nil {
			done(nil, err)
			return
		}
		out := map[string]SubscribeStatus{}
		if list := arg(args, 1); list.Type() == js.TypeObject {
			for i := range list.Length() {
				out[str(list.Index(i).Index(0))] = SubscribeStatus(str(list.Index(i).Index(1)))
			}
		}
		done(out, nil)
	}))
}

func (h jsHost) gameClub(o GameClubOptions, tap func()) (made hostButton, err error) {
	f := js.FuncOf(func(js.Value, []js.Value) any {
		tap()
		return nil
	})
	defer func() {
		if r := recover(); r != nil {
			f.Release()
			made, err = nil, &HostError{API: "createGameClubButton", Message: fmt.Sprint(r)}
		}
	}()
	v := h.v.Call("gameClub", map[string]any{"icon": o.Icon, "left": float64(o.Left), "top": float64(o.Top), "width": float64(o.Width),
		"height": float64(o.Height), "openlink": o.OpenLink}, f)
	return &jsButton{v: v, tap: f}, nil
}

// jsButton is host.js's game club button.
type jsButton struct {
	v   js.Value
	tap js.Func
}

func (b *jsButton) show() { b.v.Call("show") }
func (b *jsButton) hide() { b.v.Call("hide") }
func (b *jsButton) destroy() {
	b.v.Call("destroy")
	b.tap.Release()
}
