//go:build js && wasm && nsgominigame && nsgo_noshader

package miniprogram

import "github.com/nsgo-dev/nsgo/internal/driver"

// A mini game built without shaders (nsgo_noshader, an app that compiles none and mounts no GPU view) paints on a 2D screen and draws no shader or GPU view, as a mini program does.

// screenWebGL is the WebGL compositor of a build with shaders (minigame_gl.go): never made here.
type screenWebGL struct{}

// openGL reports that the game draws no GPU view.
func (gm *game) openGL() bool { return false }

// stepGL has nothing to step.
func (gm *game) stepGL() {}

// paintGL reports that the screen is painted in 2D.
func (gm *game) paintGL(driver.Color, bool) bool { return false }
