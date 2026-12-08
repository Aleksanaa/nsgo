//go:build windows

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

// readSecretFromTerminal reads one line from os.Stdin with console echo disabled.
func readSecretFromTerminal(prompt string) (string, error) {
	h := windows.Handle(os.Stdin.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return "", err
	}
	noEcho := mode &^ windows.ENABLE_ECHO_INPUT
	if err := windows.SetConsoleMode(h, noEcho); err != nil {
		return "", err
	}
	defer func() {
		_ = windows.SetConsoleMode(h, mode)
		fmt.Fprintln(os.Stderr)
	}()
	fmt.Fprint(os.Stderr, prompt)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
