package miniprogram

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// deviceInfo is the plain-Go snapshot read from the mini program runtime's device bridge and API surface.
type deviceInfo struct {
	SafeArea driver.Edges
	// MenuButton is the frame of the host's menu and close buttons over a mini game's screen, zero where the runtime reports none (a mini program's, or a host without getMenuButtonBoundingClientRect).
	MenuButton   driver.Bounds
	Dark         bool
	PixelRatio   float32
	FontScale    float32
	Language     string
	OS           string
	OSVersion    string
	Tablet       bool
	HasCameraAPI bool
	CanSpeak     bool
	DeviceModel  string
	// SecureRandom says the runtime seeded crypto.getRandomValues from the host's secure source (the bridge's secureRandom, random.js).
	SecureRandom bool
	// Pointer is the runtime's pointer precision, "coarse" for a mini game's touchscreen, "" where it says none.
	Pointer string
	// Audio says the host plays audio files (a mini game's createInnerAudioContext) and WebAudio that it has a WebAudioContext for sounds, their schedule and their playbacks. A mini program's runtime reports neither: its backend routes no audio.
	Audio, WebAudio bool
	// Network is the host's last reported connectivity, nil while it cannot say.
	Network *driver.Network
}

// deviceOS sets the OS the runtime reports, the device's, as a mini program has it: Simulated, as none of that OS's native parts are there, so the app's own views stand in for its system header and tab bar and a stack's pages show their Header; and Apple's keys on iOS and macOS, which Simulated alone would turn off.
func deviceOS(env *driver.Environment, os string) {
	env.OS = driver.OS(os)
	env.Simulated = true
	env.AppleKeyboard = env.OS == driver.OSIOS || env.OS == driver.OSMacOS
}

// buildEnvironment updates prev from the mini program runtime's device snapshot.
func buildEnvironment(env driver.Environment, d deviceInfo) driver.Environment {
	env.SafeArea = d.SafeArea
	env.MenuButton = d.MenuButton
	env.Dark = d.Dark
	env.PixelRatio = d.PixelRatio
	env.FontScale = d.FontScale
	env.Locale = strings.ReplaceAll(d.Language, "_", "-")
	deviceOS(&env, d.OS)
	env.OSVersion = osVersion(d.OSVersion)
	env.DeviceModel = d.DeviceModel
	env.Network = d.Network
	env.Idiom = driver.IdiomPhone
	if d.Tablet {
		env.Idiom = driver.IdiomTablet
	}
	// Mobile mini programs open the camera through chooseMedia / chooseImage (ItemTakePhoto); desktop mini program hosts do not.
	env.Camera = d.HasCameraAPI && (env.OS == driver.OSIOS || env.OS == driver.OSAndroid)
	env.Audio = d.Audio
	env.AudioSchedule = d.Audio && d.WebAudio
	env.AudioPlaybackControls = d.Audio && d.WebAudio
	env.Speak = d.CanSpeak
	env.Speech = false
	env.ScanCode = false
	env.HasWebView = false
	env.CustomCursor = false
	env.WeakRandom = !d.SecureRandom
	if d.Pointer == "coarse" {
		env.Pointer = driver.PointerCoarse
	}
	return env
}

// osVersion reads "17.4.1" as 17.4.
func osVersion(v string) driver.OSVersion {
	var out driver.OSVersion
	parts := strings.SplitN(v, ".", 3)
	for i, p := range parts[:min(len(parts), 2)] {
		n := 0
		for _, c := range p {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		if i == 0 {
			out.Major = n
		} else {
			out.Minor = n
		}
	}
	return out
}
