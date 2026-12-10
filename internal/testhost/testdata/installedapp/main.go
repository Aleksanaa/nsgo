// This app records what the Windows installer does to it, for cmd/nsgo's TestWindowsInstallerQuitsTheAppNative: each line of the file NSGO_INSTALLED_LOG names is a step it took.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

func record(step string) {
	f, err := os.OpenFile(os.Getenv("NSGO_INSTALLED_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, step)
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--restore" {
		record("restore " + strings.Join(os.Args[2:], "|"))
		if os.Getenv("NSGO_INSTALLED_HANG") != "" {
			time.Sleep(time.Hour)
		}
		os.Exit(3) // A failing command does not stop the uninstall.
	}
	nsgo.Run(app, nsgo.StartHidden())
	if len(os.Args) > 1 && os.Args[1] == "--stay" {
		record("stayed")
		time.Sleep(time.Hour)
	}
}

func app(cx *core.Scope) {
	desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)
	desktop.OnQuitRequest(cx, func(q *desktop.QuitRequest) {
		record(fmt.Sprintf("request forced=%v", q.Forced()))
		q.Cancel()
	})
	cx.OnQuit(func(context.Context) { record("quit") })
	cx.Cleanup(func() { record("cleanup") })
	desktop.SetLaunchAtLogin(cx, true)
	desktop.LaunchAtLogin(cx, func(on bool) { record(fmt.Sprintf("started login=%v", on)) })
}
