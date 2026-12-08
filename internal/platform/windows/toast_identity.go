package windows

import (
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Short IDs keep their existing WinRT identity. Longer IDs use a separate group, so an app's short ID cannot collide with a generated tag. Tags stay within the original 16 UTF-16-unit limit, also on older Windows 10 builds.
const (
	toastGroup     = "nsgo"
	toastLongGroup = "nsgo.long"

	// HRESULT_FROM_WIN32(ERROR_NOT_FOUND), returned by IToastNotifier::get_Setting
	// for an unpackaged app before Windows records its first notification.
	hrToastSettingNotFound uint32 = 0x80070490
)

func toastAppID(id string) string {
	if id == "" {
		return "dev.nsgo.app"
	}
	return id
}

// notificationPermissionFromSetting maps IToastNotifier::get_Setting's HRESULT
// and NotificationSetting enum to a driver.Notifications* status. Before an
// unpackaged app has shown a toast, Windows has no per-app settings entry yet
// and fails with ERROR_NOT_FOUND, which means notifications are not disabled.
func notificationPermissionFromSetting(hr uintptr, setting int32) int {
	if int32(hr) < 0 {
		if uint32(hr) == hrToastSettingNotFound {
			return driver.NotificationsGranted
		}
		return driver.NotificationsUnavailable
	}
	if setting == 0 {
		return driver.NotificationsGranted
	}
	return driver.NotificationsDenied
}

func toastIdentity(id string) (tag, group string) {
	if len(utf16.Encode([]rune(id))) <= 16 {
		return id, toastGroup
	}
	sum := driver.Sum256([]byte(id))
	return base64.RawURLEncoding.EncodeToString(sum[:12]), toastLongGroup
}

// toastMatches includes the raw tags older versions used for long IDs.
func toastMatches(id, tag, group string) bool {
	if id == "" {
		return group == toastGroup || group == toastLongGroup
	}
	wantTag, wantGroup := toastIdentity(id)
	return tag == wantTag && group == wantGroup || tag == id && group == toastGroup
}

// toastNonce counts the toasts shown, from the time the process first showed one, so a toast of an earlier run of the app, pressed after it ended, does not share its nonce with one this run shows.
var toastNonce struct {
	sync.Once
	n atomic.Uint64
}

// toastLaunch is the launch arguments of a toast shown with id: a nonce new for each toast, then the ID, which runs to the end and may hold any character.
func toastLaunch(id string) string {
	toastNonce.Do(func() { toastNonce.n.Store(uint64(time.Now().UnixNano())) })
	return "n=" + strconv.FormatUint(toastNonce.n.Add(1), 36) + ";id=" + id
}

// toastActionLaunch is the arguments of the button of action on a toast shown with launch arguments launch: its nonce, then the action's ID, escaped, then the toast's ID.
func toastActionLaunch(launch, action string) string {
	nonce, id, _ := strings.Cut(launch, ";")
	return nonce + ";a=" + url.QueryEscape(action) + ";" + id
}

// toastReplyInput is the ID of the text input of a reply action, which its activation's user input is keyed by.
func toastReplyInput(action string) string { return "reply:" + action }

// parseToastActivationArgs returns the ID of the toast launch arguments args name, the ID of the action whose button sent them, "" for a press of the toast, and the arguments the press is known by. It also takes the bare id=<ID> of a toast an earlier version of the app showed.
func parseToastActivationArgs(args string) (id, action, press string) {
	press = args
	rest := press
	if nonce, after, ok := strings.Cut(rest, ";"); ok && strings.HasPrefix(nonce, "n=") {
		rest = after
	}
	if a, after, ok := strings.Cut(rest, ";"); ok && strings.HasPrefix(a, "a=") {
		v, err := url.QueryUnescape(strings.TrimPrefix(a, "a="))
		if err != nil || v == "" {
			return "", "", ""
		}
		action, rest = v, after
	}
	if !strings.HasPrefix(rest, "id=") {
		return "", "", ""
	}
	return strings.TrimPrefix(rest, "id="), action, press
}
