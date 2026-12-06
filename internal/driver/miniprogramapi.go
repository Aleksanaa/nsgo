package driver

import "sync"

// MiniProgramAPI is a set of the host APIs package miniprogram reaches in a mini program or mini game, which the backend reports in Environment.MiniProgramAPIs. The runtime's host.js reports the same bits; cmd/nsgo's tests hold the two to each other.
type MiniProgramAPI uint32

// The host APIs package miniprogram reaches.
const (
	// MiniProgramLaunch: the launch and foreground options (getLaunchOptionsSync, onShow or onAppShow).
	MiniProgramLaunch MiniProgramAPI = 1 << iota
	// MiniProgramShare: sharing a card from the app's own button (shareAppMessage).
	MiniProgramShare
	// MiniProgramShareMenu: the card the host's menu shares (onShareAppMessage, or the page's) and showing the menu (showShareMenu).
	MiniProgramShareMenu
	// MiniProgramShareTicket: a group share ticket's encrypted data (getShareInfo).
	MiniProgramShareTicket
	// MiniProgramCloudStorage: the user's hosted key-value data (setUserCloudStorage).
	MiniProgramCloudStorage
	// MiniProgramRanking: the friend ranking the open data context draws on the shared canvas.
	MiniProgramRanking
	// MiniProgramRewardedAd: rewarded video ads (createRewardedVideoAd).
	MiniProgramRewardedAd
	// MiniProgramInterstitialAd: interstitial ads (createInterstitialAd).
	MiniProgramInterstitialAd
	// MiniProgramBannerAd: banner ads (createBannerAd).
	MiniProgramBannerAd
	// MiniProgramPayment: virtual payments (requestMidasPayment, requestVirtualPayment, requestGamePayment).
	MiniProgramPayment
	// MiniProgramSubscribe: subscribe messages (requestSubscribeMessage).
	MiniProgramSubscribe
	// MiniProgramGameClub: the game club button (createGameClubButton).
	MiniProgramGameClub
)

// MiniProgramRankingURI is the image source a mini game's screen painter draws the open data context's shared canvas as: package miniprogram's RankingImage.
const MiniProgramRankingURI = "nsgo-opendata:ranking"

// boundMiniProgramPayments holds per-root payment test handlers registered by nsgotest, keyed by the graph's root *core.Scope so parallel tests stay isolated.
var boundMiniProgramPayments sync.Map // map[any]any

// BindMiniProgramPayment binds a per-root payment handler for nsgotest to key (the root scope of a headless test app) and returns a function that removes the binding.
func BindMiniProgramPayment[P any](key any, pay func(P) error) func() {
	if key == nil || pay == nil {
		return func() {}
	}
	boundMiniProgramPayments.Store(key, pay)
	return func() { boundMiniProgramPayments.Delete(key) }
}

// MiniProgramPaymentFor returns the payment handler bound to key, or nil if none.
func MiniProgramPaymentFor[P any](key any) func(P) error {
	if key == nil {
		return nil
	}
	v, ok := boundMiniProgramPayments.Load(key)
	if !ok {
		return nil
	}
	fn, _ := v.(func(P) error)
	return fn
}
