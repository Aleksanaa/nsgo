package ios

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// This file builds on every system so unit tests verify iOS/iPadOS hardware
// keyboard Emacs text-command resolution on any host.

const (
	textCmdModShift   uint = 1 << 17 // UIKeyModifierShift
	textCmdModControl uint = 1 << 18 // UIKeyModifierControl
	textCmdModOption  uint = 1 << 19 // UIKeyModifierAlternate
	textCmdModCommand uint = 1 << 20 // UIKeyModifierCommand
	textCmdModMask         = textCmdModShift | textCmdModControl | textCmdModOption | textCmdModCommand
)

type iosTextCommandSpec struct {
	input    string
	flags    uint
	commands []string
}

// iosTextCommandSpecs maps standard Apple/Cocoa Emacs hardware-keyboard chords
// to the NSResponder text-editing selectors dispatched via EventTextCommand for
// inputs with InputConfig.ReportTextCommands (such as base/richeditor's hidden
// input sink).
var iosTextCommandSpecs = []iosTextCommandSpec{
	{input: "a", flags: textCmdModControl, commands: []string{"moveToBeginningOfParagraph:"}},
	{input: "e", flags: textCmdModControl, commands: []string{"moveToEndOfParagraph:"}},
	{input: "f", flags: textCmdModControl, commands: []string{"moveForward:"}},
	{input: "b", flags: textCmdModControl, commands: []string{"moveBackward:"}},
	{input: "n", flags: textCmdModControl, commands: []string{"moveDown:"}},
	{input: "p", flags: textCmdModControl, commands: []string{"moveUp:"}},
	{input: "k", flags: textCmdModControl, commands: []string{"deleteToEndOfParagraph:"}},
	{input: "y", flags: textCmdModControl, commands: []string{"yank:"}},
	{input: "d", flags: textCmdModControl, commands: []string{"deleteForward:"}},
	{input: "h", flags: textCmdModControl, commands: []string{"deleteBackward:"}},
	{input: "t", flags: textCmdModControl, commands: []string{"transpose:"}},
	{input: "o", flags: textCmdModControl, commands: []string{"insertNewlineIgnoringFieldEditor:", "moveBackward:"}},
	{input: "v", flags: textCmdModControl, commands: []string{"pageDown:"}},
	{input: "l", flags: textCmdModControl, commands: []string{"centerSelectionInVisibleArea:"}},
	{input: "j", flags: textCmdModControl, commands: []string{"insertNewlineIgnoringFieldEditor:"}},
	{input: "a", flags: textCmdModControl | textCmdModShift, commands: []string{"moveToBeginningOfParagraphAndModifySelection:"}},
	{input: "e", flags: textCmdModControl | textCmdModShift, commands: []string{"moveToEndOfParagraphAndModifySelection:"}},
	{input: "f", flags: textCmdModControl | textCmdModShift, commands: []string{"moveForwardAndModifySelection:"}},
	{input: "b", flags: textCmdModControl | textCmdModShift, commands: []string{"moveBackwardAndModifySelection:"}},
	{input: "n", flags: textCmdModControl | textCmdModShift, commands: []string{"moveDownAndModifySelection:"}},
	{input: "p", flags: textCmdModControl | textCmdModShift, commands: []string{"moveUpAndModifySelection:"}},
}

// normalizeTextCommandKey normalizes a UIKey/UIKeyCommand input string to an
// ASCII letter, falling back to the USB HID usage code (a..z = 4..29) when a
// hardware keyboard reports an empty or control character.
func normalizeTextCommandKey(chars string, hidKeyCode int) string {
	s := strings.ToLower(chars)
	if len(s) == 1 && s[0] >= 'a' && s[0] <= 'z' {
		return s
	}
	if hidKeyCode >= 4 && hidKeyCode <= 29 {
		return string(rune('a' + (hidKeyCode - 4)))
	}
	return ""
}

// textCommandChordName formats a normalized key name and masked UIKeyModifierFlags
// into the canonical keymap chord name ("ctrl+a", "ctrl+shift+a") used by
// driver.FindKey, or "" when flags cannot match an Emacs Control chord.
func textCommandChordName(name string, flags uint) string {
	masked := flags & textCmdModMask
	if name == "" || masked&textCmdModControl == 0 || masked&(textCmdModOption|textCmdModCommand) != 0 {
		return ""
	}
	if masked&textCmdModShift != 0 {
		return "ctrl+shift+" + name
	}
	return "ctrl+" + name
}

// resolveIOSTextCommands returns the NSResponder text-editing selectors for an
// iOS/iPadOS hardware keyboard chord on an input with ReportTextCommands. It
// returns nil when the input does not request text commands, is disabled, has
// active IME marked text, the surface keymap already claims the chord while
// editing text, or the chord is not a standard Emacs text-editing binding.
func resolveIOSTextCommands(cfg driver.InputConfig, composing bool, keys []driver.KeyBinding, chars string, hidKeyCode int, flags uint) []string {
	if !cfg.ReportTextCommands || cfg.Disabled || composing {
		return nil
	}
	name := normalizeTextCommandKey(chars, hidKeyCode)
	chord := textCommandChordName(name, flags)
	if chord == "" {
		return nil
	}
	if len(keys) > 0 {
		if _, bound := driver.FindKey(keys, []string{chord}, driver.KeyUseText, false); bound {
			return nil
		}
	}
	masked := flags & textCmdModMask
	for _, spec := range iosTextCommandSpecs {
		if spec.input == name && spec.flags == masked {
			return spec.commands
		}
	}
	return nil
}
