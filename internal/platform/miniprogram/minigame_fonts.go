//go:build js && wasm && nsgominigame

package miniprogram

import (
	"context"
	"errors"
	"log"
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/fontfile"
)

// A mini game has no loadFontFace: its fonts load with wx.loadFont (tt.loadFont on Douyin) from a file, which the runtime's bridge calls as nsgoMP.loadFont(path). The app's font bytes, nsgo.Fonts' read from the package as RegisterFont's, are written to the user's data folder under a name their content picks, so a launch overwrites the file the last one wrote rather than adding one, and loaded from there. wx.loadFont returns the family the host loaded the file as, which canvas fonts must name instead of the family the file names (text.go's hostFamily).

var _ driver.FontRegistrar = (*game)(nil)

// loadFonts loads the app's bundled fonts, read with read (the asset reader, over every resource root), before the engine prepares any text.
func (gm *game) loadFonts(paths []string, read func(context.Context, string) ([]byte, error)) {
	for _, p := range paths {
		rel := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(p, "asset:"), "/"), "resources/")
		data, err := read(context.Background(), rel)
		if err != nil {
			log.Printf("nsgo: font %s: %v", p, err)
			continue
		}
		if err := gm.loadFont(data); err != nil {
			log.Printf("nsgo: font %s: %v", p, err)
		}
	}
}

// RegisterFont implements driver.FontRegistrar: the host loads the font at once, so the text core prepares again after it returns (core.Scope.RegisterFont) finds the family.
func (gm *game) RegisterFont(data []byte) error {
	return gm.loadFont(data)
}

// loadFont writes data to the user's data folder, has the host load it and maps the family the file names to the family the host loaded it as.
func (gm *game) loadFont(data []byte) error {
	faces, err := fontfile.Describe(data)
	if err != nil {
		return err
	}
	if len(faces) == 0 {
		return errors.New("miniprogram: font has no faces")
	}
	if gm.bridge.Get("loadFont").Type() != js.TypeFunction {
		return errors.New("miniprogram: the host cannot load fonts")
	}
	path := gm.api.Get("env").Get("USER_DATA_PATH").String() + "/" + fontFileName(data)
	buf := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(buf, data)
	if err := jsError(func() { gm.api.Call("getFileSystemManager").Call("writeFileSync", path, buf.Get("buffer")) }); err != nil {
		return errors.New("miniprogram: font not written: " + err.Error())
	}
	family := gm.bridge.Call("loadFont", path)
	if family.Type() != js.TypeString || family.String() == "" {
		return errors.New("miniprogram: the host did not load the font " + faces[0].Family)
	}
	setHostFamily(faces[0].Family, family.String())
	gm.text.ClearWidths()
	return nil
}

// jsError runs f, returning the JavaScript exception it throws as an error.
func jsError(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(js.Error); ok {
				err = e
				return
			}
			err = errors.New("miniprogram: the host failed")
		}
	}()
	f()
	return nil
}
