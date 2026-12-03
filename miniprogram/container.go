package miniprogram

// Kind is what an app runs as: a mini program, a mini game or neither.
type Kind int

// The kinds an app runs as.
const (
	// None is every target but the mini program and mini game ones.
	None Kind = iota
	// MiniProgram is a mini program: the miniprogram_* targets.
	MiniProgram
	// MiniGame is a mini game: the minigame_* targets.
	MiniGame
)

func (k Kind) String() string {
	switch k {
	case MiniProgram:
		return "mini program"
	case MiniGame:
		return "mini game"
	}
	return "none"
}

// Platform is the app a mini program or mini game runs in, as its build target names it.
type Platform string

// The platforms NSGo builds mini programs and mini games for.
const (
	WeChat Platform = "wechat"
	QQ     Platform = "qq"
	Alipay Platform = "alipay"
	Douyin Platform = "douyin"
)

// Container is what the app runs as and in.
type Container struct {
	Kind Kind
	// Platform is the host app, "" when Kind is None.
	Platform Platform
}

// Current answers what the app runs as and in: Kind MiniGame or MiniProgram with its Platform in a build for a minigame_* or miniprogram_* target, the zero Container on every other target. It holds for the whole run, so an app can branch on it anywhere, such as to leave out links to outside the app that WeChat's review refuses in mini programs and mini games.
func Current() Container { return current() }
