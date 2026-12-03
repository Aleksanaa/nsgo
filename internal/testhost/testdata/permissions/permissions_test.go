package permissions_test

import (
	"fmt"
	"testing"

	_ "github.com/nsgo-dev/nsgo"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

// notifyApp asks for the notification permission, shows a notification and asks for the camera, each with a button, and shows each answer and the notification's press.
func notifyApp(cx *core.Scope) core.Node {
	got := core.NewSignal(cx, "none")
	cx.OnNotificationPress(func(id string) { got.Set("pressed " + id) })
	button := func(id string, press func()) core.Node {
		return core.View{Role: core.RoleButton, Label: id, TestID: id, Style: core.Style{Width: core.Pt(80), Height: core.Pt(30)},
			OnPress: func(core.PressEvent) { press() }}
	}
	return core.View{Children: []core.Node{
		button("ask", func() {
			cx.RequestNotificationPermission(func(p core.NotificationPermission) { got.Set(fmt.Sprintf("permission %d", p)) })
		}),
		button("show", func() {
			if err := cx.ShowNotification(core.Notification{ID: "n1", Title: "Hello"}, func(shown bool) { got.Set(fmt.Sprintf("shown %t", shown)) }); err != nil {
				got.Set(err.Error())
			}
		}),
		button("camera", func() {
			cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) { got.Set(fmt.Sprintf("camera %d", s)) })
		}),
		core.Text{TestID: "got", ContentFunc: got.Get},
	}}
}

func expect(t *testing.T, app *nsgotest.App, want string) {
	t.Helper()
	if got := app.Find("id:got").Text; got != want {
		t.Fatalf("the app shows %q, want %q", got, want)
	}
}

// TestGrantedNotificationShows grants the notification permission through the test, which answers the app's request and shows its notification in the platform's place on a target too, where the system's prompt would otherwise wait for a user (#3090).
func TestGrantedNotificationShows(t *testing.T) {
	app := nsgotest.Start(t, notifyApp)
	app.PermissionAnswers[core.PermissionNotifications] = core.PermissionGranted
	app.Press("id:ask")
	expect(t, app, fmt.Sprintf("permission %d", core.NotificationsGranted))
	app.Press("id:show")
	expect(t, app, "shown true")
	if len(app.Notifications) != 1 || app.Notifications[0].ID != "n1" {
		t.Fatalf("notifications = %+v, want n1", app.Notifications)
	}
	app.PressNotification("n1")
	expect(t, app, "pressed n1")
}

// TestDeniedNotificationIsNotShown denies the permission through NotificationAnswer: the app learns it is denied, and its notification does not show.
func TestDeniedNotificationIsNotShown(t *testing.T) {
	app := nsgotest.Start(t, notifyApp)
	app.NotificationAnswer = core.NotificationsDenied
	app.Press("id:ask")
	expect(t, app, fmt.Sprintf("permission %d", core.NotificationsDenied))
	app.Press("id:show")
	expect(t, app, "shown false")
	if len(app.Notifications) != 0 {
		t.Fatalf("notifications = %+v, want none", app.Notifications)
	}
}

// TestGrantPermissionAnswersTheApp has the user turn notifications on before the app asks, and the test answers the camera's request as it answers notifications'.
func TestGrantPermissionAnswersTheApp(t *testing.T) {
	app := nsgotest.Start(t, notifyApp)
	app.GrantPermission(core.PermissionNotifications)
	app.Press("id:show")
	expect(t, app, "shown true")
	app.PermissionAnswers[core.PermissionCamera] = core.PermissionDenied
	app.Press("id:camera")
	expect(t, app, fmt.Sprintf("camera %d", core.PermissionDenied))
}
