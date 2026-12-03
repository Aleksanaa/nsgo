package miniprogram

// host is the runtime's nsgoMP.host (host.js), behind which each platform's APIs take one shape. Its callbacks run on the host's goroutine; the package's functions post them to the engine's.
type host interface {
	launch() Launch
	// onShow listens for returns to the foreground and returns what stops it.
	onShow(fn func(Launch)) (off func())
	share(c ShareCard, done func(error))
	// setShareCard sets the card the share menu shares, nil for the platform's own.
	setShareCard(c *ShareCard)
	showShareMenu(withShareTicket bool, done func(error))
	shareInfo(ticket string, done func(ShareInfo, error))
	setCloudStorage(kv map[string]string, done func(error))
	ranking(r Ranking, ratio float64)
	ad(kind adKind, unitID string, frame BannerFrame, ev adEvents) (hostAd, error)
	pay(p Payment, done func(error))
	subscribe(templateIDs []string, done func(map[string]SubscribeStatus, error))
	gameClub(o GameClubOptions, tap func()) (hostButton, error)
}

// hostAd is an ad the host made.
type hostAd interface {
	load(done func(error))
	show(done func(error))
	hide()
	destroy()
}

// hostButton is a button the host draws over the game.
type hostButton interface {
	show()
	hide()
	destroy()
}

// platform is the running mini program's or mini game's host, nil elsewhere; tests replace it.
var platform = platformHost
