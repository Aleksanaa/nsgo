//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestSecureFieldPasteEvents checks that a Masked NSSecureTextField's field editor (NsgoSecureEditor) enables and performs Paste and Paste and Match Style, dispatches OnPaste, and respects PasteBehavior.
func TestSecureFieldPasteEvents(t *testing.T) {
	if os.Getenv("NSGO_TEST_SECURE_PASTE_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_SECURE_PASTE_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const title = "nsgo-secure-paste"
	var (
		mu         sync.Mutex
		pasted     []string
		reportOnly []string
		valText    string
		repText    string
	)
	done := make(chan error, 1)
	go func() {
		var live *surface
		main := func(fn func()) {
			barrier := make(chan struct{})
			apple.OnMain(func() {
				defer close(barrier)
				fn()
			})
			<-barrier
		}
		wait := func(want string) error {
			deadline := time.Now().Add(5 * time.Second)
			last := ""
			for time.Now().Before(deadline) {
				main(func() {
					for s := range surfaces {
						if s.window != 0 && strings.HasPrefix(apple.GoString(s.window.Send(sel("title"))), title) {
							live = s
						}
					}
					if live != nil {
						last = apple.GoString(live.window.Send(sel("title")))
					}
				})
				if last == want {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("window did not reach %q: it shows %q", want, last)
		}
		key := func(name string) {
			apple.OnMain(func() {
				if live == nil {
					finish()
					return
				}
				for _, b := range live.keys {
					if b.Key == name {
						live.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: b.ID})
					}
				}
			})
		}
		choose := func(role driver.MenuRole) (err error) {
			main(func() {
				edit := nsApp().Send(sel("mainMenu")).Send(selItemAtIndex, 0).Send(sel("submenu"))
				for i := range objc.Send[int](edit, sel("numberOfItems")) {
					if it := edit.Send(selItemAtIndex, i); live.roleFallback[uint32(objc.Send[int](it, sel("tag")))] == role {
						edit.Send(sel("performActionForItemAtIndex:"), i)
						return
					}
				}
				err = fmt.Errorf("the Edit menu has no %s item", role.Label())
			})
			return err
		}
		setPasteboard := func(s string) {
			main(func() {
				pb := generalPasteboard()
				pb.Send(sel("clearContents"))
				pb.Send(sel("setString:forType:"), apple.NSString(s), apple.NSString(pasteboardText))
			})
		}
		waitCond := func(desc string, fn func() bool) error {
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				if fn() {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("timed out waiting for %s", desc)
		}
		check := func() error {
			if err := wait(title + "|ready"); err != nil {
				return err
			}
			key("mod+1")
			if err := wait(title + "|insert"); err != nil {
				return err
			}
			setPasteboard("mac-secret-123")
			if err := choose(driver.MenuPaste); err != nil {
				return err
			}
			if err := waitCond("insert field OnPaste and OnChange", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return len(pasted) == 1 && pasted[0] == "mac-secret-123" && valText == "mac-secret-123"
			}); err != nil {
				mu.Lock()
				defer mu.Unlock()
				return fmt.Errorf("%w (pasted=%q, valText=%q)", err, pasted, valText)
			}

			// Paste and Match Style also routes through NsgoSecureEditor.
			setPasteboard("-end")
			if err := choose(driver.MenuPasteAndMatchStyle); err != nil {
				return err
			}
			if err := waitCond("pasteAsPlainText OnPaste and OnChange", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return len(pasted) == 2 && pasted[1] == "-end" && valText == "mac-secret-123-end"
			}); err != nil {
				mu.Lock()
				defer mu.Unlock()
				return fmt.Errorf("%w (pasted=%q, valText=%q)", err, pasted, valText)
			}

			// PasteReport delivers OnPaste without inserting text into the secure field.
			key("mod+2")
			if err := wait(title + "|report"); err != nil {
				return err
			}
			setPasteboard("report-only-secret")
			if err := choose(driver.MenuPaste); err != nil {
				return err
			}
			if err := waitCond("report-only OnPaste", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return len(reportOnly) == 1 && reportOnly[0] == "report-only-secret"
			}); err != nil {
				mu.Lock()
				defer mu.Unlock()
				return fmt.Errorf("%w (reportOnly=%q, repText=%q)", err, reportOnly, repText)
			}
			mu.Lock()
			gotRep := repText
			mu.Unlock()
			if gotRep != "" {
				return fmt.Errorf("PasteReport secure field text = %q, want empty", gotRep)
			}
			return nil
		}
		err := check()
		key("mod+q")
		done <- err
	}()
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) {
			cx.SetMainView(func(cx *core.Scope) core.Node {
				var insertRef, reportRef core.Ref
				focused := core.NewSignal(cx, "ready")
				val := core.NewSignal(cx, "")
				rep := core.NewSignal(cx, "")
				cx.Effect(func() { cx.SetTitle(title + "|" + focused.Get()) })
				cx.SetApplicationMenu([]core.MenuItem{{Label: "Edit", Items: []core.MenuItem{
					{Role: core.MenuPaste, OnSelect: func() {}},
					{Role: core.MenuPasteAndMatchStyle, OnSelect: func() {}},
				}}})
				cx.OnKeyWith("mod+1", core.KeyOptions{When: core.KeyAlways}, insertRef.Focus)
				cx.OnKeyWith("mod+2", core.KeyOptions{When: core.KeyAlways}, reportRef.Focus)
				cx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways}, cx.Quit)
				return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(140)}, Children: []core.Node{
					core.Input{
						TestID: "insert",
						Ref:    &insertRef,
						Masked: true,
						Value:  val.Get,
						OnChange: func(s string) {
							val.Set(s)
							mu.Lock()
							valText = s
							mu.Unlock()
						},
						OnPaste: func(p core.PasteEvent) {
							mu.Lock()
							pasted = append(pasted, p.Text)
							mu.Unlock()
						},
						OnFocus: func() { focused.Set("insert") },
						Style:   core.Style{Height: core.Pt(30)},
					},
					core.Input{
						TestID:        "report",
						Ref:           &reportRef,
						Masked:        true,
						PasteBehavior: core.PasteReport,
						Value:         rep.Get,
						OnChange: func(s string) {
							rep.Set(s)
							mu.Lock()
							repText = s
							mu.Unlock()
						},
						OnPaste: func(p core.PasteEvent) {
							mu.Lock()
							reportOnly = append(reportOnly, p.Text)
							mu.Unlock()
						},
						OnFocus: func() { focused.Set("report") },
						Style:   core.Style{Height: core.Pt(30)},
					},
				}}
			})
		}), Options{Title: title, Width: 240, Height: 140})
	})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
