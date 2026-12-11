//go:build windows

package windows

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Optional services linked only when core calls their enablers.
var (
	winImages              driver.Service[func(*window, *view, *driver.ImageConfig) bool]
	winImageDraw           driver.Service[func(*painter, *view, driver.Color, rectF)]
	winImageSizes          driver.Service[func(*window, *driver.MountItem)]
	winCanvasImageOp       driver.Service[func(*canvasPlayer, *driver.DrawOp)]
	winCanvasAtlasOp       driver.Service[func(*canvasPlayer, *driver.DrawOp)]
	winCanvasVerticesOp    driver.Service[func(*canvasPlayer, *driver.DrawOp)]
	winCanvasKeep          driver.Service[func(*window, string)]
	winCanvasRelease       driver.Service[func(*window, string)]
	winCanvasClose         driver.Service[func(*window)]
	winCanvasLimit         driver.Service[func(*window, int64)]
	winCanvasTrim          driver.Service[func(*window)]
	winRenderDrawings      driver.Service[func(*window, uint32, *driver.RenderDrawingRequest)]
	winOffscreenDraw       driver.Service[func(*painter, *view, *imageSlot, rectF)]
	winReleaseOffscreens   driver.Service[func(*window, uint64)]
	winAuthSessions        driver.Service[func(*window, uint32, driver.AuthRequest)]
	winAuthClose           driver.Service[func(*window)]
	winClipboardImages     driver.Service[func(*window, []byte)]
	winClipboardReadImages driver.Service[func([]byte) *driver.ClipboardImage]
	winAudios              driver.Service[func(*window, uint32, *driver.AudioRequest)]
	winAudioClose          driver.Service[func(*window)]
	winNowPlayings         driver.Service[func(*window, uint32, *driver.NowPlayingUpdate)]
	winNowPlayingClear     driver.Service[func(*window)]
	winPermissions         driver.Service[func(*window, uint32, driver.PermissionRequest)]
	winPermissionClose     driver.Service[func(*window)]
	winSensors             driver.Service[func(*window, *driver.MountItem)]
	winSensorClose         driver.Service[func(*window)]
	winSpeeches            driver.Service[func(*window, uint32, driver.SpeechRequest)]
	winSpeechClose         driver.Service[func(*window)]
	winSpeaks              driver.Service[func(*window, uint32, driver.SpeakRequest)]
	winCameras             driver.Service[func(*window, *driver.MountItem)]
	winCameraClose         driver.Service[func(*window)]
	winNotifications       driver.Service[func(*window, *driver.MountItem)]
	winNotifyRearm         driver.Service[func(*window)]
	winNotifyStop          driver.Service[func()]
	winBiometrics          driver.Service[func(*window, *driver.MountItem)]
	winBiometricClose      driver.Service[func(*window)]
	winDiscoveries         driver.Service[func(*window, *driver.MountItem)]
	winCaptures            driver.Service[func(*window, driver.NodeID, uint32)]
	winQuickLooks          driver.Service[func(*window, *driver.QuickLookRequest)]
	winFilePickers         driver.Service[func(*window, *driver.MountItem)]
	winFilePickerClose     driver.Service[func(*window)]
	winPointerLocks        driver.Service[func(*window, *driver.MountItem)]
	winPointerRelease      driver.Service[func(*window, bool)]
	winPointerMotion       driver.Service[func(*window, uintptr)]
	winDiskSpaces          driver.Service[func(*window, string, uint32)]
	winAwakeKeep           driver.Service[func(*window, uint32, driver.KeepAwake)]
	winAwakeRelease        driver.Service[func(*window, uint32)]
	winAwakeReleaseAll     driver.Service[func(*window)]
	winCustomCursor        driver.Service[func(*window, *driver.CustomCursor) uintptr]
	winTrayApply           driver.Service[func(*window, driver.TrayConfig)]
	winTrayMenu            driver.Service[func(*window, uint32, []driver.MenuEntry, uint32)]
	winTrayRemoveAll       driver.Service[func(*window)]
	winCustomCursorClose   driver.Service[func(*window)]
	winMenuIcons           driver.Service[func(*window, driver.MenuIcon) uintptr]
	winAlerts              driver.Service[func(*window)]
)

// EnableImages implements driver.ImageEnabler.
func (*window) EnableImages() {
	enableHTTP()
	winImages.Enable((*window).setImage)
	winImageDraw.Enable((*painter).drawImage)
}

// EnableImageSizes implements driver.ImageSizeEnabler.
func (*window) EnableImageSizes() {
	enableHTTP()
	winImageSizes.Enable((*window).imageInfo)
}

// EnableCanvasImages implements driver.CanvasImageEnabler.
func (*window) EnableCanvasImages() {
	enableHTTP()
	winCanvasImageOp.Enable((*canvasPlayer).image)
	winCanvasAtlasOp.Enable((*canvasPlayer).atlas)
	winCanvasKeep.Enable((*window).keepCanvasImage)
	winCanvasRelease.Enable((*window).releaseCanvasImage)
	winCanvasClose.Enable((*window).closeCanvasImages)
	winCanvasLimit.Enable((*window).setCanvasImageCacheLimit)
	winCanvasTrim.Enable((*window).trimCanvasImages)
}

// EnableCanvasVertices implements driver.CanvasVerticesEnabler.
func (*window) EnableCanvasVertices() { winCanvasVerticesOp.Enable((*canvasPlayer).vertices) }

// EnableRenderDrawing implements driver.RenderDrawingEnabler.
func (*window) EnableRenderDrawing() {
	enableHTTP()
	winRenderDrawings.Enable((*window).renderDrawing)
}

// EnableOffscreen implements driver.OffscreenEnabler.
func (*window) EnableOffscreen() {
	winOffscreenDraw.Enable((*painter).drawOffscreenImage)
	winReleaseOffscreens.Enable((*window).releaseOffscreen)
}

// EnableAuthSessions implements driver.AuthSessionEnabler.
func (*window) EnableAuthSessions() {
	winAuthSessions.Enable((*window).authSession)
	winAuthClose.Enable(func(w *window) { w.loopback.Close() })
}

// EnableClipboardImages implements driver.ClipboardImageEnabler.
func (*window) EnableClipboardImages() {
	winClipboardImages.Enable((*window).setClipboardImage)
	winClipboardReadImages.Enable(pngOf)
}

// EnableAudio implements driver.AudioEnabler.
func (*window) EnableAudio() {
	enableHTTP()
	winAudios.Enable((*window).audioCommand)
	winAudioClose.Enable((*window).closeAudio)
}

// EnableNowPlaying implements driver.NowPlayingEnabler.
func (*window) EnableNowPlaying() {
	enableHTTP()
	winNowPlayings.Enable((*window).setNowPlaying)
	winNowPlayingClear.Enable((*window).clearNowPlaying)
}

// EnablePermissions implements driver.PermissionEnabler.
func (*window) EnablePermissions() {
	winPermissions.Enable((*window).permission)
	winPermissionClose.Enable(endWindowGuide)
}

// EnableSensors implements driver.SensorEnabler.
func (*window) EnableSensors() {
	winSensors.Enable(func(w *window, it *driver.MountItem) {
		if it.Sensor().Command == driver.SensorStop {
			cancelWindowsLocation(w, it.Count, it.Sensor().Generation)
		} else {
			w.sensorLocation(it.Count, *it.Sensor())
		}
	})
	winSensorClose.Enable(endWindowLocation)
}

// EnableSpeech implements driver.SpeechEnabler.
func (*window) EnableSpeech() {
	winSpeeches.Enable((*window).speech)
	winSpeechClose.Enable((*window).closeSpeech)
}

// EnableSpeak implements driver.SpeakEnabler.
func (*window) EnableSpeak() { winSpeaks.Enable((*window).speak) }

// EnableCamera implements driver.CameraEnabler.
func (*window) EnableCamera() {
	winCameras.Enable(func(w *window, it *driver.MountItem) {
		if it.Kind == driver.ItemScanCode {
			w.scanCode(*it.Scan(), it.Count)
		} else {
			w.takePhoto(*it.Pick(), it.Count)
		}
	})
	winCameraClose.Enable(endWindowScanner)
}

// EnableNotifications implements driver.NotificationEnabler.
func (w *window) EnableNotifications() {
	winNotifications.Enable((*window).notify)
	winNotifyRearm.Enable((*window).rearmToastRepeats)
	winNotifyStop.Enable(stopToastRepeats)
	if w != nil && w.hwnd != 0 {
		w.rearmToastRepeats()
	}
}

// EnableAlerts implements driver.AlertEnabler.
func (*window) EnableAlerts() { winAlerts.Enable((*window).showAlert) }

// EnableBiometric implements driver.BiometricEnabler.
func (*window) EnableBiometric() {
	winBiometrics.Enable(func(w *window, it *driver.MountItem) {
		if it.Kind == driver.ItemBiometricAvailability {
			if it.On {
				w.deviceCredentialAvailable(it.Count)
			} else {
				w.biometricAvailability(it.Count)
			}
		} else {
			w.biometricAuthenticate(it.Count, it.Value)
		}
	})
	winBiometricClose.Enable(endWindowBiometrics)
}

// EnableDiscovery implements driver.DiscoveryEnabler.
func (*window) EnableDiscovery() { winDiscoveries.Enable((*window).handleDiscovery) }

// EnableCapture implements driver.CaptureEnabler.
func (*window) EnableCapture() { winCaptures.Enable((*window).capture) }

// EnableQuickLook implements driver.QuickLookEnabler.
func (*window) EnableQuickLook() { winQuickLooks.Enable((*window).quickLook) }

// EnableFilePickers implements driver.FilePickerEnabler.
func (*window) EnableFilePickers() {
	winFilePickers.Enable(func(w *window, it *driver.MountItem) {
		switch it.Kind {
		case driver.ItemPickImages:
			w.pickImages(*it.Pick(), it.Count)
		case driver.ItemPickFiles:
			w.pickFiles(*it.Files(), it.Count)
		case driver.ItemPickDirectories:
			w.pickDirectories(*it.Directories(), it.Count)
		case driver.ItemOpenDirectory:
			w.openDirectory(it.Value, it.Count)
		case driver.ItemPickScreenColor:
			w.pickScreenColor(it.Count)
		case driver.ItemOpenFile:
			w.openFile(*it.Open(), it.Count)
		case driver.ItemRevealFile:
			w.revealFile(*it.Open(), it.Count)
		case driver.ItemTrashFile:
			w.trashFile(*it.Open(), it.Count)
		case driver.ItemShare:
			w.share(*it.Share(), it.Count)
		case driver.ItemSaveFile:
			w.saveFile(*it.Save(), it.Count)
		}
	})
	winFilePickerClose.Enable((*window).closeShare)
}

// EnablePointerLock implements driver.PointerLockEnabler.
func (*window) EnablePointerLock() {
	winPointerLocks.Enable((*window).setPointerLock)
	winPointerRelease.Enable((*window).releasePointer)
	winPointerMotion.Enable((*window).rawPointerMotion)
}

// EnableDiskSpace implements driver.DiskSpaceEnabler.
func (*window) EnableDiskSpace() {
	winDiskSpaces.Enable(func(w *window, path string, id uint32) { go w.diskSpace(path, id) })
}

// EnableAwake implements driver.AwakeEnabler.
func (*window) EnableAwake() {
	winAwakeKeep.Enable((*window).keepAwake)
	winAwakeRelease.Enable((*window).releaseAwake)
	winAwakeReleaseAll.Enable((*window).releaseAllAwake)
}

// EnableCustomCursors implements driver.CustomCursorEnabler.
func (*window) EnableCustomCursors() {
	enableHTTP()
	winCustomCursor.Enable((*window).customHCURSOR)
	winCustomCursorClose.Enable((*window).closeCustomCursors)
}

// EnableMenuIcons implements driver.MenuIconEnabler.
func (*window) EnableMenuIcons() {
	enableHTTP()
	winMenuIcons.Enable((*window).menuIconBitmap)
}

// EnableTrays implements driver.TrayEnabler.
func (*window) EnableTrays() {
	winTrayApply.Enable((*window).applyTray)
	winTrayMenu.Enable((*window).trayMenu)
	winTrayRemoveAll.Enable((*window).removeTrays)
}
