//go:build windows

package windows

import (
	"encoding/xml"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A toast plays its file only in an MSIX package, else its named sound, else the default, and nothing when silent.
func TestToastXMLAudio(t *testing.T) {
	for _, test := range []struct {
		n        driver.Notification
		packaged bool
		src      string
		silent   bool
	}{
		{driver.Notification{}, false, "", false},
		{driver.Notification{Silent: true}, true, "", true},
		{driver.Notification{Sound: driver.NotificationSound{File: "sounds/approval 1.wav", Name: "Notification.Reminder"}}, true, "ms-appx:///sounds/approval%201.wav", false},
		{driver.Notification{Sound: driver.NotificationSound{File: "sounds/approval.wav", Name: "Notification.Reminder"}}, false, "ms-winsoundevent:Notification.Reminder", false},
		{driver.Notification{Sound: driver.NotificationSound{Name: "ms-winsoundevent:Notification.SMS"}}, false, "ms-winsoundevent:Notification.SMS", false},
		{driver.Notification{Sound: driver.NotificationSound{File: "sounds/approval.wav"}}, false, "", false},
	} {
		test.n.ID, test.n.Title = "x", "X"
		var toast struct {
			Audio *struct {
				Src    string `xml:"src,attr"`
				Silent string `xml:"silent,attr"`
			} `xml:"audio"`
		}
		if err := xml.Unmarshal([]byte(toastXML(test.n, toastLaunch("x"), test.packaged)), &toast); err != nil {
			t.Fatal(err)
		}
		var src string
		var silent bool
		if toast.Audio != nil {
			src, silent = toast.Audio.Src, toast.Audio.Silent == "true"
		}
		if src != test.src || silent != test.silent {
			t.Errorf("%+v packaged %v: audio %q silent %v, want %q %v", test.n.Sound, test.packaged, src, silent, test.src, test.silent)
		}
	}
}
