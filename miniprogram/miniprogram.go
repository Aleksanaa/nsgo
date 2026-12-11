// Package miniprogram reaches the host APIs WeChat's and Douyin's mini programs and mini games are built around for growth and revenue: the options the app launched or came back with, share cards and the host's share menu, a group's share ticket, the user's hosted data and the friend ranking the open data context draws, rewarded, interstitial and banner ads, virtual payments, subscribe messages and the game club button.
//
// Current tells whether the app runs as a mini program or a mini game, and in which platform's app, on every target.
//
// Each call answers ErrUnsupported, without asking the host, where cx.Env().HasMiniProgramAPI is false for its API: on every other target, on QQ and Alipay, and where the platform does not document the API for a mini program or a mini game (docs/public/en/building/mini-programs.md lists which). Answers run on cx's engine goroutine through core.Scope.Post, and none runs once cx is disposed.
//
// Experimental: this package targets experimental mini program and mini game
// hosts and its API may change without a deprecation window (see api-stability.yaml).
package miniprogram

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ErrUnsupported is what every call answers where the host has no such API; errors.Is(err, errors.ErrUnsupported) holds too.
var ErrUnsupported = fmt.Errorf("miniprogram: the host has no such API: %w", errors.ErrUnsupported)

// ErrCancelled is what a share or a payment answers when the user cancelled it.
var ErrCancelled = errors.New("miniprogram: cancelled")

// HostError is a host API's failure: its name, the platform's code (errCode, errNo or errno, 0 when it gave none) and its message (errMsg).
type HostError struct {
	API     string
	Code    int
	Message string
}

func (e *HostError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("miniprogram: %s: %s (%d)", e.API, e.Message, e.Code)
	}
	return fmt.Sprintf("miniprogram: %s: %s", e.API, e.Message)
}

// Launch is what the app launched or came back to the foreground with.
type Launch struct {
	// Scene is the platform's scene value: WeChat's number in decimal (1007 for a chat's share card), Douyin's string as it is.
	Scene string
	// Query is the query a share card or a link opened the app with, such as a ShareCard's.
	Query map[string]string
	// ShareTicket names the group a WeChat share card was opened from, for ShareTicketInfo and a group ranking.
	ShareTicket string
	// Referrer is the mini program, official account or app that opened this one.
	Referrer Referrer
	// Path is the code package path a mini program opened at; empty in a mini game.
	Path string
}

// Referrer is the mini program, official account or app that opened this one.
type Referrer struct {
	AppID string
	// ExtraData is the data it passed, as JSON.
	ExtraData string
}

// ShareCard is what a share shows and opens the app with.
type ShareCard struct {
	// Title is the card's title; empty for the platform's (the app's name).
	Title string
	// ImageURL is the card's picture, a URL or a package path (5:4 on WeChat); empty for the platform's. Douyin's mini games take the picture from the developer console and ignore it.
	ImageURL string
	// TemplateID is a share material the platform approved: WeChat's imageUrlId, Douyin's templateId.
	TemplateID string
	// Query is what the app opens with from the card, key1=val1&key2=val2, which Launch.Query and OnShow hand back.
	Query string
}

// ShareInfo is a group share ticket's data, encrypted for the app's server, which holds the session key that decrypts it (WeChat's openGId).
type ShareInfo struct {
	EncryptedData, IV string
	// CloudID is set for mini programs with WeChat's cloud development.
	CloudID string
}

// Ranking asks the open data context for a friend ranking.
type Ranking struct {
	// Key is the hosted data key the scores are under, as SetCloudStorage wrote them: the value's wxgame.score or ttgame.score, else the number it is.
	Key string
	// ShareTicket ranks a WeChat group's members instead of the user's friends.
	ShareTicket string
	// Width and Height are the ranking's size in points: the image view's that shows it.
	Width, Height core.Points
	// Dark draws light text for a dark background.
	Dark bool
}

// RankingImage is the source of an image view that shows the friend ranking ShowRanking asks for: a mini game's screen painter draws the open data context's shared canvas there, and again every frame while the view shows, as the context draws when the friends' data arrives. The platforms allow the shared canvas onto the screen canvas only, so the ranking ignores TintColor and leaves nsgo dev -automation's screenshots blank where it shows.
var RankingImage = core.ImageSource{URI: driver.MiniProgramRankingURI}

// BannerFrame places a banner ad, in points: its left edge, top and width, which the platform scales its height to.
type BannerFrame struct {
	Left, Top, Width core.Points
}

// Payment is a virtual payment's request in the platform's own fields, which the app's server signs: WeChat's mini games' requestMidasPayment (mode, env, offerId, currencyType, buyQuantity, outTradeNo, ...) or, with Item, requestMidasPaymentGameItem (signData, paySig, signature); WeChat's mini programs' requestVirtualPayment (signData, mode, paySig, signature); Douyin's requestGamePayment (mode, env, currencyType, platform, buyQuantity, customId, goodType, ...).
type Payment struct {
	Params map[string]any
	// Item buys an item directly in a WeChat mini game (requestMidasPaymentGameItem) rather than game currency.
	Item bool
}

// SubscribeStatus is the user's answer for one subscribe message template.
type SubscribeStatus string

// The statuses the platforms answer.
const (
	SubscribeAccept          SubscribeStatus = "accept"
	SubscribeAcceptWithAudio SubscribeStatus = "acceptWithAudio"
	SubscribeAcceptWithAlert SubscribeStatus = "acceptWithAlert"
	SubscribeReject          SubscribeStatus = "reject"
	SubscribeBan             SubscribeStatus = "ban"
	SubscribeFilter          SubscribeStatus = "filter"
	// SubscribeFail is Douyin's for a template it could not ask about.
	SubscribeFail SubscribeStatus = "fail"
)

// Accepted reports whether the user subscribed, so the app's server may send the template's message.
func (s SubscribeStatus) Accepted() bool {
	return s == SubscribeAccept || s == SubscribeAcceptWithAudio || s == SubscribeAcceptWithAlert
}

// GameClubOptions place the game club button, which the host draws over the game, in points.
type GameClubOptions struct {
	// Icon is WeChat's: green (the default), white, dark or light.
	Icon                     string
	Left, Top, Width, Height core.Points
	// OpenLink opens a post, topic or event page of the club, the ID WeChat's MP console gives for it.
	OpenLink string
}

// supported reports whether cx's host has api.
func supported(cx *core.Scope, api core.MiniProgramAPI) bool {
	return cx != nil && core.Untracked(cx, func() bool { return cx.Env().HasMiniProgramAPI(api) })
}

// bridge is the host where cx has api, or nil.
func bridge(cx *core.Scope, api core.MiniProgramAPI) host {
	if !supported(cx, api) {
		return nil
	}
	return platform()
}

// post runs fn on cx's engine goroutine.
func post(cx *core.Scope, fn func()) {
	if cx == nil {
		fn()
		return
	}
	cx.Post(fn)
}

// answer is done posted to cx, nil for a nil done.
func answer(cx *core.Scope, done func(error)) func(error) {
	return func(err error) {
		if done != nil {
			post(cx, func() { done(err) })
		}
	}
}

// MenuButton returns the frame of the menu and close buttons the host keeps over a mini game's screen (WeChat's and Douyin's capsule), in the surface's points, read tracked so a binding follows it as the screen resizes or turns; the zero Bounds where the host draws none, as in a mini program and on every other target. The touches on it go to the host, and core.Env.SafeArea leaves it out so a game's background can still reach under it: keep what is tapped or read clear of it, as in
//
//	if m := miniprogram.MenuButton(cx); m.Size.Width > 0 {
//		top = max(top, m.Origin.Y+m.Size.Height+8) // below the capsule
//	}
func MenuButton(cx *core.Scope) core.Bounds { return cx.Env().MenuButton() }

// LaunchOptions answers what the app launched with: the scene, the query of the share card or link that opened it, a WeChat group's share ticket and the referrer. Each return to the foreground goes to OnShow.
func LaunchOptions(cx *core.Scope) (Launch, error) {
	h := bridge(cx, core.MiniProgramLaunch)
	if h == nil {
		return Launch{}, ErrUnsupported
	}
	return h.launch(), nil
}

// OnShow runs fn with what the app came back to the foreground with, each time it does while cx lives: a warm start from a share card carries its query here.
func OnShow(cx *core.Scope, fn func(Launch)) {
	h := bridge(cx, core.MiniProgramLaunch)
	if h == nil || fn == nil {
		return
	}
	off := h.onShow(func(l Launch) { post(cx, func() { fn(l) }) })
	cx.Cleanup(off)
}

// Share opens the host's share sheet for card from the app's own button, in a mini game. WeChat reports nothing back, so done gets nil once the sheet is asked for; Douyin answers its result, ErrCancelled when the user closes the sheet. A mini program shares only through its menu (OnShareRequest).
func Share(cx *core.Scope, card ShareCard, done func(error)) {
	reply := answer(cx, done)
	h := bridge(cx, core.MiniProgramShare)
	if h == nil {
		reply(ErrUnsupported)
		return
	}
	h.share(card, reply)
}

// OnShareRequest makes fn's card what the host's share menu shares while cx lives: fn runs at once and again whenever the signals it reads change, as the host asks for the card synchronously, so the menu shares the latest. In a mini program the card opens the app's page with its Query. It shows the menu's share item, which stays hidden until the app calls OnShareRequest or ShowShareMenu where the platform leaves that to the app (WeChat, and Douyin's mini programs below base library 2.91.0), and hides it again when cx ends unless ShowShareMenu asked for it. Without a card, the menu shares the app with the platform's title and picture.
func OnShareRequest(cx *core.Scope, fn func() ShareCard) {
	h := bridge(cx, core.MiniProgramShareMenu)
	if h == nil || fn == nil {
		return
	}
	cx.Effect(func() {
		c := fn()
		h.setShareCard(&c)
	})
	cx.Cleanup(func() { h.setShareCard(nil) })
}

// ShowShareMenu shows the share item in the host's menu for the rest of the run, on WeChat with a group's share ticket in what a card shared to a group launches with when withShareTicket. Until the app calls it or OnShareRequest, NSGo keeps the item hidden where the platform does (WeChat, and Douyin's mini programs below base library 2.91.0); elsewhere the platform decides, and Douyin's mini programs show it on every page from 2.91.0.
func ShowShareMenu(cx *core.Scope, withShareTicket bool, done func(error)) {
	reply := answer(cx, done)
	h := bridge(cx, core.MiniProgramShareMenu)
	if h == nil {
		reply(ErrUnsupported)
		return
	}
	h.showShareMenu(withShareTicket, reply)
}

// ShareTicketInfo answers a WeChat group share ticket's encrypted data, for the app's server to decrypt.
func ShareTicketInfo(cx *core.Scope, ticket string, done func(ShareInfo, error)) {
	reply := func(info ShareInfo, err error) {
		if done != nil {
			post(cx, func() { done(info, err) })
		}
	}
	h := bridge(cx, core.MiniProgramShareTicket)
	if h == nil {
		reply(ShareInfo{}, ErrUnsupported)
		return
	}
	if ticket == "" {
		reply(ShareInfo{}, errors.New("miniprogram: ShareTicketInfo needs a share ticket"))
		return
	}
	h.shareInfo(ticket, reply)
}

// SetCloudStorage writes the user's hosted key-value data in a mini game, which the friend ranking reads: at most 128 keys a user, a key at most 128 bytes and a key and value together at most 1024. A ranked value is JSON whose wxgame (WeChat) or ttgame (Douyin) object holds score and update_time.
func SetCloudStorage(cx *core.Scope, kv map[string]string, done func(error)) {
	reply := answer(cx, done)
	h := bridge(cx, core.MiniProgramCloudStorage)
	if h == nil {
		reply(ErrUnsupported)
		return
	}
	for _, k := range slices.Sorted(maps.Keys(kv)) {
		if k == "" || len(k) > 128 || len(k)+len(kv[k]) > 1024 {
			reply(fmt.Errorf("miniprogram: hosted data key %q: a key is 1 to 128 bytes and a key and its value at most 1024", k))
			return
		}
	}
	h.setCloudStorage(kv, reply)
}

// ShowRanking has the open data context draw the friend ranking r asks for, which an image view whose Source is RankingImage shows at r's size. It needs nsgo.yaml's minigame.friend_ranking, which declares the context.
func ShowRanking(cx *core.Scope, r Ranking) error {
	h := bridge(cx, core.MiniProgramRanking)
	if h == nil {
		return ErrUnsupported
	}
	if strings.TrimSpace(r.Key) == "" {
		return errors.New("miniprogram: ShowRanking needs the hosted data key the scores are under")
	}
	ratio := float64(core.Untracked(cx, cx.Env().PixelRatio))
	if ratio <= 0 {
		ratio = 1
	}
	h.ranking(r, ratio)
	return nil
}

// RequestPayment asks the host for the virtual payment p describes and answers done: nil once the platform reports it paid, which the app's server confirms with the platform before delivering, else a core.PurchaseError: core.PurchaseCancelled (wrapped with ErrCancelled) when the user cancels, core.PurchaseFailed wrapping the HostError otherwise, and core.PurchasesUnavailable with ErrUnsupported where there is no such API.
func RequestPayment(cx *core.Scope, p Payment, done func(error)) {
	reply := answer(cx, done)
	if !supported(cx, core.MiniProgramPayment) {
		reply(errors.Join(core.PurchasesUnavailable, ErrUnsupported))
		return
	}
	if h := platform(); h != nil {
		h.pay(p, reply)
		return
	}
	if root, _, _ := core.FrameState(cx); root != nil {
		if pay := driver.MiniProgramPaymentFor[Payment](root); pay != nil {
			reply(normalizePaymentError(pay(p)))
			return
		}
	}
	reply(errors.Join(core.PurchasesUnavailable, ErrUnsupported))
}

// normalizePaymentError ensures a test payment hook's error carries the same core.PurchaseError and miniprogram sentinel guarantees as a real host reply.
func normalizePaymentError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, core.PurchasesUnavailable) || errors.Is(err, ErrUnsupported):
		if !errors.Is(err, core.PurchasesUnavailable) {
			return errors.Join(core.PurchasesUnavailable, err)
		}
		if !errors.Is(err, ErrUnsupported) {
			return errors.Join(err, ErrUnsupported)
		}
		return err
	case errors.Is(err, core.PurchaseCancelled) || errors.Is(err, ErrCancelled):
		if !errors.Is(err, core.PurchaseCancelled) {
			return errors.Join(core.PurchaseCancelled, err)
		}
		if !errors.Is(err, ErrCancelled) {
			return errors.Join(err, ErrCancelled)
		}
		return err
	default:
		if _, ok := errors.AsType[core.PurchaseError](err); ok {
			return err
		}
		return fmt.Errorf("%w: %w", core.PurchaseFailed, err)
	}
}

// paymentError is the error a payment's host failure answers.
func paymentError(api string, code int, message string, cancelled, unsupported bool) error {
	switch {
	case unsupported:
		return errors.Join(core.PurchasesUnavailable, ErrUnsupported)
	case cancelled:
		return errors.Join(core.PurchaseCancelled, ErrCancelled)
	}
	return fmt.Errorf("%w: %w", core.PurchaseFailed, &HostError{API: api, Code: code, Message: message})
}

// RequestSubscribeMessage asks the user to subscribe to the message templates (WeChat takes up to 5, Douyin 3, all one-off or all long-term), which it may only do after a tap or a payment, and answers each template's status.
func RequestSubscribeMessage(cx *core.Scope, templateIDs []string, done func(map[string]SubscribeStatus, error)) {
	reply := func(m map[string]SubscribeStatus, err error) {
		if done != nil {
			post(cx, func() { done(m, err) })
		}
	}
	h := bridge(cx, core.MiniProgramSubscribe)
	if h == nil {
		reply(nil, ErrUnsupported)
		return
	}
	if len(templateIDs) == 0 {
		reply(nil, errors.New("miniprogram: RequestSubscribeMessage needs a template ID"))
		return
	}
	h.subscribe(slices.Clone(templateIDs), reply)
}
