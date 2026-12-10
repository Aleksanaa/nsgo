//go:build linux && !android

package linux

import (
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/speechd"
)

// Optional services linked only when core calls their enablers.
var (
	linuxImages            driver.Service[func(*window, *view, *driver.ImageConfig) bool]
	linuxImageSnapshot     driver.Service[func(*window, *view, driver.Color, uintptr, float64, float64)]
	linuxImageSizes        driver.Service[func(*window, *driver.MountItem)]
	linuxCanvasImageOp     driver.Service[func(*canvasPlayer, *driver.DrawOp)]
	linuxCanvasAtlasOp     driver.Service[func(*canvasPlayer, *driver.DrawOp)]
	linuxCanvasVerticesOp  driver.Service[func(*canvasPlayer, *driver.DrawOp)]
	linuxCanvasKeep        driver.Service[func(*window, string)]
	linuxCanvasRelease     driver.Service[func(*window, string)]
	linuxCanvasClose       driver.Service[func(*window)]
	linuxCanvasLimit       driver.Service[func(*window, int64)]
	linuxCanvasTrim        driver.Service[func(*window)]
	linuxRenderDrawings    driver.Service[func(*window, uint32, *driver.RenderDrawingRequest)]
	linuxOffscreenShow     driver.Service[func(*window, *view, *imageSlot, driver.ImageSource)]
	linuxReleaseOffscreens driver.Service[func(*window, uint64)]
	linuxAuthSessions      driver.Service[func(*window, uint32, driver.AuthRequest)]
	linuxAuthClose         driver.Service[func(*window)]
	linuxClipboardImages   driver.Service[func([]byte)]
	linuxAudios            driver.Service[func(*window, uint32, *driver.AudioRequest)]
	linuxAudioClose        driver.Service[func(*window)]
	linuxPermissions       driver.Service[func(*window, *driver.MountItem)]
	linuxPermissionClose   driver.Service[func(*window)]
	linuxSensors           driver.Service[func(*window, *driver.MountItem)]
	linuxSensorClose       driver.Service[func(*window)]
	linuxSpeaks            driver.Service[func(*window, *driver.MountItem)]
	linuxCameras           driver.Service[func(*window, *driver.MountItem)]
	linuxCameraClose       driver.Service[func(*window)]
	linuxNotifications     driver.Service[func(*window, *driver.MountItem)]
	linuxNotificationsStop driver.Service[func()]
	linuxDiscoveries       driver.Service[func(*window, *driver.MountItem)]
	linuxDiscoveryClose    driver.Service[func(*window)]
	linuxCaptures          driver.Service[func(*window, driver.NodeID, uint32)]
	linuxQuickLooks        driver.Service[func(*window, *driver.QuickLookRequest)]
	linuxQuickLookClose    driver.Service[func(*window)]
	linuxFilePickers       driver.Service[func(*window, *driver.MountItem)]
	linuxFilePickerClose   driver.Service[func(*window)]
	linuxPointerLocks      driver.Service[func(*window, *driver.MountItem)]
	linuxPointerRelease    driver.Service[func(*window, bool)]
	linuxDiskSpaces        driver.Service[func(*window, string, uint32)]
	linuxAwakeKeep         driver.Service[func(*window, uint32, driver.KeepAwake)]
	linuxAwakeRelease      driver.Service[func(*window, uint32)]
	linuxAwakeEnd          driver.Service[func(time.Duration) bool]
	linuxAwakeReleaseAll   driver.Service[func(*window)]
	linuxTrayApply         driver.Service[func(*window, driver.TrayConfig)]
	linuxTrayMenu          driver.Service[func(*window, *linuxTray, []driver.MenuEntry, uint32)]
	linuxTrayRemoveAll     driver.Service[func(*window)]
	linuxCustomCursor      driver.Service[func(*window, *driver.CustomCursor, driver.Cursor) (uintptr, string)]
	linuxCustomCursorClose driver.Service[func(*window)]
	linuxMenuIconPNG       driver.Service[func(driver.MenuIcon, int, bool) []byte]
	linuxAlerts            driver.Service[func(*window, *driver.AlertConfig)]

	linuxNotifyCBOnce    sync.Once
	linuxQuickLookCBOnce sync.Once
	linuxColorPickCBOnce sync.Once
)

// EnableImages implements driver.ImageEnabler.
func (*window) EnableImages() {
	enableHTTP()
	linuxImages.Enable((*window).setImage)
	linuxImageSnapshot.Enable((*window).snapshotImage)
}

// EnableImageSizes implements driver.ImageSizeEnabler.
func (*window) EnableImageSizes() {
	enableHTTP()
	linuxImageSizes.Enable((*window).imageInfo)
}

// EnableCanvasImages implements driver.CanvasImageEnabler.
func (*window) EnableCanvasImages() {
	enableHTTP()
	linuxCanvasImageOp.Enable((*canvasPlayer).image)
	linuxCanvasAtlasOp.Enable((*canvasPlayer).atlas)
	linuxCanvasKeep.Enable((*window).keepCanvasImage)
	linuxCanvasRelease.Enable((*window).releaseCanvasImage)
	linuxCanvasClose.Enable((*window).closeCanvasImages)
	linuxCanvasLimit.Enable((*window).setCanvasImageCacheLimit)
	linuxCanvasTrim.Enable((*window).trimCanvasImages)
}

// EnableCanvasVertices implements driver.CanvasVerticesEnabler.
func (*window) EnableCanvasVertices() { linuxCanvasVerticesOp.Enable((*canvasPlayer).vertices) }

// EnableRenderDrawing implements driver.RenderDrawingEnabler.
func (*window) EnableRenderDrawing() {
	enableHTTP()
	linuxRenderDrawings.Enable((*window).renderDrawing)
}

// EnableOffscreen implements driver.OffscreenEnabler.
func (*window) EnableOffscreen() {
	linuxOffscreenShow.Enable((*window).showOffscreen)
	linuxReleaseOffscreens.Enable((*window).releaseOffscreen)
}

// EnableAuthSessions implements driver.AuthSessionEnabler.
func (*window) EnableAuthSessions() {
	linuxAuthSessions.Enable((*window).authSession)
	linuxAuthClose.Enable(func(w *window) { w.loopback.Close() })
}

// EnableClipboardImages implements driver.ClipboardImageEnabler.
func (*window) EnableClipboardImages() { linuxClipboardImages.Enable(setClipboardImage) }

// EnableAudio implements driver.AudioEnabler.
func (*window) EnableAudio() {
	enableHTTP()
	linuxAudios.Enable((*window).audioCommand)
	linuxAudioClose.Enable((*window).closeAudio)
}

// EnablePermissions implements driver.PermissionEnabler.
func (*window) EnablePermissions() {
	linuxPermissions.Enable(func(w *window, it *driver.MountItem) {
		if it.Permission().Name == driver.PermissionNotifications && it.Permission().Command != driver.PermissionOpenSettings && it.Permission().Command != driver.PermissionStopGuide {
			w.notificationPermissionGuide(it.Count)
			return
		}
		w.permission(it.Count, *it.Permission())
	})
	linuxPermissionClose.Enable((*window).closePermissions)
}

// EnableSensors implements driver.SensorEnabler.
func (*window) EnableSensors() {
	linuxSensors.Enable(handleGeoClue)
	linuxSensorClose.Enable(stopGeoClue)
}

// EnableSpeak implements driver.SpeakEnabler.
func (*window) EnableSpeak() {
	linuxSpeaks.Enable(func(w *window, it *driver.MountItem) {
		speechd.Handle(it.Count, *it.Speak(), w.engine.Dispatch)
	})
}

// EnableCamera implements driver.CameraEnabler.
func (*window) EnableCamera() {
	linuxCameras.Enable(func(w *window, it *driver.MountItem) {
		if it.Kind == driver.ItemScanCode {
			w.scanCode(*it.Scan(), it.Count)
		} else {
			w.takePhoto(*it.Pick(), it.Count)
		}
	})
	linuxCameraClose.Enable((*window).closeScanner)
}

// EnableNotifications implements driver.NotificationEnabler.
func (*window) EnableNotifications() {
	linuxNotifyCBOnce.Do(func() {
		cbNotificationAction = newCallback(notificationActionCallback)
		cbNotificationClosed = newCallback(notificationClosedCallback)
		cbNotificationReplied = newCallback(notificationRepliedCallback)
	})
	linuxNotifications.Enable((*window).notify)
	linuxNotificationsStop.Enable(stopScheduledNotifications)
}

// EnableDiscovery implements driver.DiscoveryEnabler.
func (*window) EnableDiscovery() {
	linuxDiscoveries.Enable(func(w *window, it *driver.MountItem) {
		w.discovery.handle(it, w.engine.Dispatch)
	})
	linuxDiscoveryClose.Enable(func(w *window) { w.discovery.close() })
}

// EnableCapture implements driver.CaptureEnabler.
func (*window) EnableCapture() { linuxCaptures.Enable((*window).capture) }

// EnableQuickLook implements driver.QuickLookEnabler.
func (*window) EnableQuickLook() {
	linuxQuickLookCBOnce.Do(func() {
		cbPreviewSelection = newCallback(previewSelectionCallback)
		cbPreviewProperties = newCallback(previewPropertiesCallback)
		cbPreviewOwner = newCallback(previewOwnerCallback)
	})
	linuxQuickLooks.Enable((*window).quickLook)
	linuxQuickLookClose.Enable((*window).closeQuickLook)
}

// EnableFilePickers implements driver.FilePickerEnabler.
func (*window) EnableFilePickers() {
	linuxColorPickCBOnce.Do(func() {
		cbColorPickResponse = newCallback(colorPickResponse)
	})
	linuxFilePickers.Enable(func(w *window, it *driver.MountItem) {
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
	linuxFilePickerClose.Enable(func(w *window) {
		w.cancelColorPick()
		w.closeFileChoices()
		w.closeShares()
		w.closeSaveDialogs()
	})
}

// EnablePointerLock implements driver.PointerLockEnabler.
func (*window) EnablePointerLock() {
	linuxPointerLocks.Enable((*window).setPointerLock)
	linuxPointerRelease.Enable((*window).releasePointer)
}

// EnableDiskSpace implements driver.DiskSpaceEnabler.
func (*window) EnableDiskSpace() {
	linuxDiskSpaces.Enable(func(w *window, path string, id uint32) { go w.diskSpace(path, id) })
}

// EnableAwake implements driver.AwakeEnabler.
func (*window) EnableAwake() {
	linuxAwakeKeep.Enable((*window).keepAwake)
	linuxAwakeRelease.Enable((*window).releaseAwake)
	linuxAwakeEnd.Enable(endAwake)
	linuxAwakeReleaseAll.Enable((*window).releaseAllAwake)
}

// EnableCustomCursors implements driver.CustomCursorEnabler.
func (*window) EnableCustomCursors() {
	enableHTTP()
	linuxCustomCursor.Enable((*window).customGdkCursor)
	linuxCustomCursorClose.Enable((*window).closeCustomCursors)
}

// EnableMenuIcons implements driver.MenuIconEnabler.
func (*window) EnableMenuIcons() {
	enableHTTP()
	linuxMenuIconPNG.Enable(menuIconPNG)
}

// EnableTrays implements driver.TrayEnabler.
func (*window) EnableTrays() {
	linuxTrayApply.Enable((*window).applyTray)
	linuxTrayMenu.Enable((*window).trayMenuShown)
	linuxTrayRemoveAll.Enable((*window).removeTrays)
}

// EnableAlerts implements driver.AlertEnabler.
func (*window) EnableAlerts() { linuxAlerts.Enable((*window).showAlert) }
