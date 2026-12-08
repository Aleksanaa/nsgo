//go:build js && wasm

package miniprogram

import (
	"context"
	"fmt"
	"syscall/js"
)

// gameAssets finds a mini program's or mini game's resources in its packages through the runtime's bridge, and loads the subpackage one is in the first time a reader needs it. nsgo.yaml's miniprogram.subpackages and minigame.subpackages move resources into subpackages at build time (cmd/nsgo/minigame_subpackages.go), and the runtime's config.js maps each moved resource to its subpackage: those marked preload are loaded before Go starts, the others on the first read of any of their files, by the asset reader (ReadAsset, sounds, fonts), an image (image views, canvas images and ImageSize/PrefetchImage), a video or a player. The runtime loads a subpackage once whoever asks, and a load that fails is tried again on the next read; every reader waiting for it gets the failure as its error.
type gameAssets struct {
	// bridge is nsgoMP.
	bridge js.Value
}

// path is the package path of the file of p, a resource path under resources/.
func (a gameAssets) path(p string) string {
	return a.bridge.Call("assetPath", p).String()
}

// roots are the folders to read p from, each ending in "/": the main package's resources/ or its subpackage's, both with and without a leading slash, as hosts differ on how they read a package path.
func (a gameAssets) roots(p string) []string {
	list := a.bridge.Call("assetRoots", p)
	roots := make([]string, list.Length())
	for i := range roots {
		roots[i] = list.Index(i).String()
	}
	return roots
}

// ready reports whether p can be read now, loading nothing.
func (a gameAssets) ready(p string) bool {
	return a.bridge.Call("assetSubpackage", p).Type() != js.TypeString
}

// need reports true when p can be read now: it is in the main package or a subpackage already loaded. Otherwise it has the runtime load p's subpackage, returns false, and calls done on a goroutine of its own, with no lock held, with nil once the subpackage is loaded or with the reason it did not load.
func (a gameAssets) need(p string, done func(error)) bool {
	name := a.bridge.Call("assetSubpackage", p)
	if name.Type() != js.TypeString {
		return true
	}
	var answer js.Func
	answer = js.FuncOf(func(_ js.Value, args []js.Value) any {
		answer.Release()
		var err error
		if len(args) > 0 && args[0].Type() == js.TypeString {
			err = &subpackageError{name: name.String(), asset: p, msg: args[0].String()}
		}
		go done(err)
		return nil
	})
	a.bridge.Call("loadSubpackage", name.String(), answer)
	return false
}

// wait is need for a reader that blocks: nil once p can be read, the subpackage's failure, or ctx's error.
func (a gameAssets) wait(ctx context.Context, p string) error {
	answer := make(chan error, 1)
	if a.need(p, func(err error) { answer <- err }) {
		return nil
	}
	select {
	case err := <-answer:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// locate answers the asset reader's question for a mini game: the roots to read p from once its subpackage is loaded.
func (a gameAssets) locate(ctx context.Context, p string) ([]string, error) {
	if err := a.wait(ctx, p); err != nil {
		return nil, err
	}
	return a.roots(p), nil
}

// subpackageError is the subpackage an asset is in not loading.
type subpackageError struct {
	name, asset, msg string
}

func (e *subpackageError) Error() string {
	return fmt.Sprintf("miniprogram: subpackage %s, which holds %s, did not load: %s", e.name, e.asset, e.msg)
}
