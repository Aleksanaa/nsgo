package menutext

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestLabel(t *testing.T) {
	for _, c := range []struct {
		lang, label, app, want string
		role                   driver.MenuRole
	}{
		{lang: "zh-Hans", role: driver.MenuPaste, want: "粘贴"},
		{lang: "zh-Hans", role: driver.MenuPaste, label: "Paste", want: "粘贴"},
		{lang: "zh-Hans", role: driver.MenuQuit, app: "Neorio", want: "退出 Neorio"},
		{lang: "en", role: driver.MenuAbout, app: "Neorio", want: "About Neorio"},
		{lang: "en", role: driver.MenuAbout, want: "About"},
		{lang: "de", role: driver.MenuClose, want: "Close"},
		{lang: "zh-Hans", role: driver.MenuPaste, label: "Paste Text", want: "Paste Text"},
		{lang: "zh-Hans", label: "Paste", want: "Paste"},
		{lang: "zh-Hans", role: driver.MenuPasteAndMatchStyle, want: "粘贴并匹配样式"},
		{lang: "zh-Hans", role: driver.MenuDelete, want: "删除"},
		{lang: "zh-Hans", role: driver.MenuStartSpeaking, want: "开始讲话"},
		{lang: "zh-Hans", role: driver.MenuStopSpeaking, want: "停止讲话"},
		{lang: "zh-Hans", role: driver.MenuBringAllToFront, want: "前置全部窗口"},
		{lang: "zh-Hans", role: driver.MenuServices, want: "服务"},
		{lang: "zh-Hans", role: driver.MenuWindowMenu, want: "窗口"},
		{lang: "zh-Hans", role: driver.MenuHelpMenu, want: "帮助"},
		{lang: "zh-Hans", role: driver.MenuHelpMenu, label: "Hilfe", want: "Hilfe"},
		{lang: "ja", role: driver.MenuAbout, app: "Neorio", want: "Neorioについて"},
		{lang: "ja", role: driver.MenuHide, app: "Neorio", want: "Neorioを隠す"},
		{lang: "ja", role: driver.MenuHideOthers, want: "ほかを隠す"},
		{lang: "ja", role: driver.MenuShowAll, want: "すべてを表示"},
		{lang: "ja", role: driver.MenuQuit, app: "Neorio", want: "Neorioを終了"},
		{lang: "ja", role: driver.MenuUndo, want: "取り消す"},
		{lang: "ja", role: driver.MenuRedo, want: "やり直す"},
		{lang: "ja", role: driver.MenuCut, want: "カット"},
		{lang: "ja", role: driver.MenuCopy, want: "コピー"},
		{lang: "ja", role: driver.MenuPaste, want: "ペースト"},
		{lang: "ja", role: driver.MenuSelectAll, want: "すべてを選択"},
		{lang: "ja", role: driver.MenuMinimize, want: "しまう"},
		{lang: "ja", role: driver.MenuZoom, want: "拡大/縮小"},
		{lang: "ja", role: driver.MenuWindowMenu, want: "ウィンドウ"},
		{lang: "ja", role: driver.MenuHelpMenu, want: "ヘルプ"},
		{lang: "ja", role: driver.MenuServices, want: "サービス"},
		{lang: "ja", role: driver.MenuBringAllToFront, want: "すべてを手前に移動"},
	} {
		e := driver.MenuEntry{Label: c.label, Role: c.role}
		if got := Label(c.lang, &e, c.app); got != c.want {
			t.Errorf("Label(%q, %+v, %q) = %q, want %q", c.lang, e, c.app, got, c.want)
		}
	}
}

// TestEveryRoleIsSaid holds each role's catalog label in the source language to the English one core fills in, which Label recognizes as no label of the app's own.
func TestEveryRoleIsSaid(t *testing.T) {
	for r := driver.MenuAbout; r.Label() != ""; r++ {
		e := driver.MenuEntry{Role: r}
		if got := Label("en", &e, ""); got != r.Label() {
			t.Errorf("Label(en, %v) = %q, want %q", r, got, r.Label())
		}
		e.Label = r.Label()
		for _, lang := range []string{"ja", "zh-Hans"} {
			if got := Label(lang, &e, ""); got == "" || got == r.Label() {
				t.Errorf("Label(%s, %v) = %q, want a translation", lang, r, got)
			}
		}
	}
}

func TestMnemonic(t *testing.T) {
	for _, test := range []struct {
		label string
		want  rune
	}{
		{"File", 'f'},
		{"Édit", 'é'},
		{"Файл", 'ф'},
		// NSGo's labels mark no access key: '&' shows as itself.
		{"E&xit", 'e'},
		{"&Help", 'h'},
		{"(Beta) Tools", 'b'},
		{"123", '1'},
		{"---", 0},
	} {
		if got := Mnemonic(test.label); got != test.want {
			t.Errorf("Mnemonic(%q) = %q, want %q", test.label, got, test.want)
		}
	}
}
