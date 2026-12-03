package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// MiniProgramAPI is a set of the host APIs package miniprogram reaches in a mini program or mini game, which Env.HasMiniProgramAPI reports.
type MiniProgramAPI = driver.MiniProgramAPI

// The host APIs package miniprogram reaches, for Env.HasMiniProgramAPI and Environment.MiniProgramAPIs.
const (
	MiniProgramLaunch         = driver.MiniProgramLaunch
	MiniProgramShare          = driver.MiniProgramShare
	MiniProgramShareMenu      = driver.MiniProgramShareMenu
	MiniProgramShareTicket    = driver.MiniProgramShareTicket
	MiniProgramCloudStorage   = driver.MiniProgramCloudStorage
	MiniProgramRanking        = driver.MiniProgramRanking
	MiniProgramRewardedAd     = driver.MiniProgramRewardedAd
	MiniProgramInterstitialAd = driver.MiniProgramInterstitialAd
	MiniProgramBannerAd       = driver.MiniProgramBannerAd
	MiniProgramPayment        = driver.MiniProgramPayment
	MiniProgramSubscribe      = driver.MiniProgramSubscribe
	MiniProgramGameClub       = driver.MiniProgramGameClub
)
