package miniprogram

import (
	"github.com/nsgo-dev/nsgo/core"
)

// The ads the host shows, which need the platform's ad units (WeChat's 流量主, Douyin's 流量主 in its console). The host draws them over the app; while a rewarded or interstitial ad shows, the game is paused.

// adKind is the kind of ad host.js makes.
type adKind string

const (
	adRewarded     adKind = "rewarded"
	adInterstitial adKind = "interstitial"
	adBanner       adKind = "banner"
)

// adEvents are what the host reports of an ad, on the host's goroutine.
type adEvents struct {
	load   func()
	close  func(completed bool)
	error  func(error)
	resize func(width, height core.Points)
}

// ad is the state each kind of ad shares: its host object, made on the first Load or Show, and the app's handlers.
type ad struct {
	cx        *core.Scope
	kind      adKind
	api       core.MiniProgramAPI
	unitID    string
	frame     BannerFrame
	h         hostAd
	destroyed bool
	onClose   func(completed bool)
	onError   func(error)
	onResize  func(width, height core.Points)
}

func newAd(cx *core.Scope, kind adKind, api core.MiniProgramAPI, unitID string) *ad {
	a := &ad{cx: cx, kind: kind, api: api, unitID: unitID}
	if cx != nil {
		cx.Cleanup(a.destroy)
	}
	return a
}

// made is the host's ad, made the first time it is needed, or the error that stops it.
func (a *ad) made() (hostAd, error) {
	if a.destroyed {
		return nil, &HostError{API: "ad", Message: "the ad was destroyed"}
	}
	if a.h != nil {
		return a.h, nil
	}
	h := bridge(a.cx, a.api)
	if h == nil {
		return nil, ErrUnsupported
	}
	ev := adEvents{
		load: func() {},
		close: func(completed bool) {
			post(a.cx, func() {
				if a.onClose != nil && !a.destroyed {
					a.onClose(completed)
				}
			})
		},
		error: func(err error) {
			post(a.cx, func() {
				if a.onError != nil && !a.destroyed {
					a.onError(err)
				}
			})
		},
		resize: func(w, h core.Points) {
			post(a.cx, func() {
				if a.onResize != nil && !a.destroyed {
					a.onResize(w, h)
				}
			})
		},
	}
	made, err := h.ad(a.kind, a.unitID, a.frame, ev)
	if err != nil {
		return nil, err
	}
	a.h = made
	return made, nil
}

func (a *ad) load(done func(error)) {
	reply := answer(a.cx, done)
	h, err := a.made()
	if err != nil {
		reply(err)
		return
	}
	h.load(reply)
}

func (a *ad) show(done func(error)) {
	reply := answer(a.cx, done)
	h, err := a.made()
	if err != nil {
		reply(err)
		return
	}
	h.show(reply)
}

func (a *ad) destroy() {
	if a.destroyed {
		return
	}
	a.destroyed = true
	if a.h != nil {
		a.h.destroy()
		a.h = nil
	}
}

// RewardedAd is a rewarded video ad: the user earns the reward by watching it to its end, which OnClose reports. WeChat's mini games and Douyin's keep one per game, WeChat's mini programs one per page, so RewardedAds alive at once share it: OnClose runs only for the one that showed it last, OnError for the one that loaded or showed it last, and the host's ad is destroyed with the last of them.
type RewardedAd struct{ a *ad }

// NewRewardedAd makes a rewarded video ad of the platform's ad unit, destroyed with cx.
func NewRewardedAd(cx *core.Scope, unitID string) *RewardedAd {
	return &RewardedAd{newAd(cx, adRewarded, core.MiniProgramRewardedAd, unitID)}
}

// Load fetches an ad, answering nil once one is ready to show; ErrUnsupported where the host has none, a HostError otherwise (WeChat's 1004 when it has no ad for the user, which is no fault).
func (r *RewardedAd) Load(done func(error)) { r.a.load(done) }

// Show shows the ad, loading one and trying once more if none is ready, and answers nil once it shows.
func (r *RewardedAd) Show(done func(error)) { r.a.show(done) }

// OnClose runs fn when the user closes the ad, completed when they watched it to its end and so earned the reward.
func (r *RewardedAd) OnClose(fn func(completed bool)) { r.a.onClose = fn }

// OnError runs fn with the host's failures to load or show an ad.
func (r *RewardedAd) OnError(fn func(error)) { r.a.onError = fn }

// Destroy releases the ad; its calls then fail.
func (r *RewardedAd) Destroy() { r.a.destroy() }

// InterstitialAd is an interstitial ad, shown between the game's scenes.
type InterstitialAd struct{ a *ad }

// NewInterstitialAd makes an interstitial ad of the platform's ad unit, destroyed with cx.
func NewInterstitialAd(cx *core.Scope, unitID string) *InterstitialAd {
	return &InterstitialAd{newAd(cx, adInterstitial, core.MiniProgramInterstitialAd, unitID)}
}

// Load fetches an ad, answering nil once one is ready to show.
func (i *InterstitialAd) Load(done func(error)) { i.a.load(done) }

// Show shows the ad, loading one and trying once more if none is ready, and answers nil once it shows.
func (i *InterstitialAd) Show(done func(error)) { i.a.show(done) }

// OnClose runs fn when the user closes the ad.
func (i *InterstitialAd) OnClose(fn func()) {
	if fn == nil {
		i.a.onClose = nil
		return
	}
	i.a.onClose = func(bool) { fn() }
}

// OnError runs fn with the host's failures to load or show an ad.
func (i *InterstitialAd) OnError(fn func(error)) { i.a.onError = fn }

// Destroy releases the ad; its calls then fail.
func (i *InterstitialAd) Destroy() { i.a.destroy() }

// BannerAd is a banner ad the host draws over the game at its frame, in a mini game.
type BannerAd struct{ a *ad }

// NewBannerAd makes a banner ad of the platform's ad unit at frame, destroyed with cx. It loads as Load or Show first makes it.
func NewBannerAd(cx *core.Scope, unitID string, frame BannerFrame) *BannerAd {
	a := newAd(cx, adBanner, core.MiniProgramBannerAd, unitID)
	a.frame = frame
	return &BannerAd{a}
}

// Load makes the banner and answers nil once its ad has loaded.
func (b *BannerAd) Load(done func(error)) { b.a.load(done) }

// Show shows the banner and answers nil once it shows.
func (b *BannerAd) Show(done func(error)) { b.a.show(done) }

// Hide hides the banner.
func (b *BannerAd) Hide() {
	if b.a.h != nil {
		b.a.h.hide()
	}
}

// OnResize runs fn with the banner's size once the host scales it to its width.
func (b *BannerAd) OnResize(fn func(width, height core.Points)) { b.a.onResize = fn }

// OnError runs fn with the host's failures to load or show the banner.
func (b *BannerAd) OnError(fn func(error)) { b.a.onError = fn }

// Destroy removes the banner; its calls then fail.
func (b *BannerAd) Destroy() { b.a.destroy() }

// GameClubButton is a WeChat mini game's game club button, which the host draws over the game and which opens the game's club.
type GameClubButton struct {
	cx        *core.Scope
	h         hostButton
	onTap     func()
	destroyed bool
}

// NewGameClubButton makes the game club button o places, shown until Hide or Destroy, and destroyed with cx; ErrUnsupported where the host has none.
func NewGameClubButton(cx *core.Scope, o GameClubOptions) (*GameClubButton, error) {
	h := bridge(cx, core.MiniProgramGameClub)
	if h == nil {
		return nil, ErrUnsupported
	}
	b := &GameClubButton{cx: cx}
	made, err := h.gameClub(o, func() {
		post(cx, func() {
			if b.onTap != nil && !b.destroyed {
				b.onTap()
			}
		})
	})
	if err != nil {
		return nil, err
	}
	b.h = made
	cx.Cleanup(b.Destroy)
	return b, nil
}

// Show shows the button.
func (b *GameClubButton) Show() {
	if !b.destroyed {
		b.h.show()
	}
}

// Hide hides the button.
func (b *GameClubButton) Hide() {
	if !b.destroyed {
		b.h.hide()
	}
}

// OnTap runs fn each time the user taps the button, as the host opens the club.
func (b *GameClubButton) OnTap(fn func()) { b.onTap = fn }

// Destroy removes the button.
func (b *GameClubButton) Destroy() {
	if b.destroyed {
		return
	}
	b.destroyed = true
	b.h.destroy()
}
