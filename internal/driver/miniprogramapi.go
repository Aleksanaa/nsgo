package driver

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
