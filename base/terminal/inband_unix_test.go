//go:build darwin || linux

package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestInBandResizeSIGWINCHOrder verifies that resizing a local PTY with DEC
// mode 2048 enabled updates the kernel PTY winsize (posting SIGWINCH) before
// the in-band CSI 48 report reaches the child process.
func TestInBandResizeSIGWINCHOrder(t *testing.T) {
	if os.Getenv("NSGO_TEST_INBAND_CHILD") == "1" {
		runInBandResizeChild()
		return
	}
	term := newTerminal(t, Options{
		Command: []string{
			"/bin/sh", "-c", `stty raw -echo; exec "$@"`, "sh",
			os.Args[0], "-test.run=^" + t.Name() + "$",
		},
		Env: []string{"NSGO_TEST_INBAND_CHILD=1"},
	})
	term.ResizePixels(40, 12, 8, 16)

	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(term.Text(), "READY") {
		if time.Now().After(deadline) {
			t.Fatalf("child never became ready; output = %q", term.Text())
		}
		time.Sleep(10 * time.Millisecond)
	}

	term.ResizePixels(55, 17, 10, 20)

	select {
	case <-term.Done():
	case <-time.After(10 * time.Second):
		t.Fatalf("child never exited after resize; output = %q", term.Text())
	}

	out := term.Text()
	if code := term.ExitCode(); code != 0 {
		t.Fatalf("child exited with code %d; output = %q", code, out)
	}
	wantInit := `INIT="\x1b[48;12;40;192;320t"`
	if !strings.Contains(out, wantInit) {
		t.Errorf("output missing %s; output = %q", wantInit, out)
	}
	wantReport := `REPORT="\x1b[48;17;55;340;550t"`
	if !strings.Contains(out, wantReport) {
		t.Errorf("output missing %s; output = %q", wantReport, out)
	}
	// Because PTY.Resize (TIOCSWINSZ) runs before vt.Terminal.Resize queues the
	// mode 2048 report, stty size read immediately upon receiving the report
	// must already observe the resized dimensions.
	if !strings.Contains(out, "STTY=17 55") {
		t.Errorf("stty size upon receiving mode 2048 report was not updated yet; output = %q", out)
	}
	if !strings.Contains(out, "WINCH=true") {
		t.Errorf("SIGWINCH was not delivered on resize; output = %q", out)
	}
}

func runInBandResizeChild() {
	winch := make(chan os.Signal, 4)
	signal.Notify(winch, syscall.SIGWINCH)

	readUntilT := func() (string, error) {
		var buf []byte
		var b [1]byte
		for {
			n, err := os.Stdin.Read(b[:])
			if n > 0 {
				buf = append(buf, b[0])
				if b[0] == 't' {
					return string(buf), nil
				}
			}
			if err != nil {
				return string(buf), err
			}
		}
	}

	// Enable DEC mode 2048 and consume the initial size report.
	_, _ = os.Stdout.WriteString("\x1b[?2048h")
	initReport, err := readUntilT()
	if err != nil {
		fmt.Printf("ERR=init:%v\r\n", err)
		os.Exit(1)
	}
	fmt.Printf("INIT=%q\r\nREADY\r\n", initReport)

	// Wait for the resized in-band report, then immediately inspect kernel PTY
	// winsize (TIOCGWINSZ via stty size) and SIGWINCH delivery.
	report, err := readUntilT()
	if err != nil {
		fmt.Printf("ERR=resize:%v\r\n", err)
		os.Exit(1)
	}
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	sizeOut, err := cmd.Output()
	if err != nil {
		fmt.Printf("ERR=stty:%v\r\n", err)
		os.Exit(1)
	}
	gotWinch := false
	select {
	case <-winch:
		gotWinch = true
	case <-time.After(2 * time.Second):
	}
	fmt.Printf("REPORT=%q\r\nSTTY=%s\r\nWINCH=%v\r\n", report, strings.TrimSpace(string(sizeOut)), gotWinch)
	os.Exit(0)
}
