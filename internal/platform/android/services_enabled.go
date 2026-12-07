//go:build android || nsgoandroidhost

package android

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/svgdecode"
)

// Optional services linked only when core calls their enablers.
var (
	andImages           driver.Service[func(*surface, *treeView, *driver.MountBatch, *[]pixelFrame) ([]uint32, []imageLoad)]
	andImageLoad        driver.Service[func(*surface, imageLoad)]
	andImageSizes       driver.Service[func(*surface, uint32, driver.MountItem)]
	andCameras          driver.Service[func(*surface, uint32, *driver.MountBatch) *driver.MountBatch]
	andScanReports      driver.Service[func(*surface, *reader)]
	andDiscoveries      driver.Service[func(*surface, uint32, uint32, *driver.DiscoveryRequest)]
	andDiscoveryReplies driver.Service[func(*surface, *reader)]
	andDiskSpaces       driver.Service[func(*surface, uint32, uint32, string)]
	andDiskSpaceReplies driver.Service[func(*surface, *reader)]
	andNowPlaying       driver.Service[func(*surface, uint32, *driver.NowPlayingUpdate)]
	andNowPlayingCmd    driver.Service[func(*surface, *reader)]
	andAudioStage       driver.Service[func(*surface, uint32, *driver.MountBatch)]
	andAudioLimit       driver.Service[func(*surface, uint32, *driver.MountBatch) *driver.MountBatch]
	andAudioReport      driver.Service[func(*surface, *reader)]
	andAudioOutReport   driver.Service[func(*surface, *reader)]
	andSensors          driver.Service[func(*surface, []byte)]
	andOpenDir          driver.Service[func(*surface, uint32, uint32, string)]
	andReleaseDir       driver.Service[func(*surface, uint32, uint32, string)]
	andPickFolders      driver.Service[func(*surface, uint64)]
	andFolderReply      driver.Service[func(*surface, *reader)]
)

// EnableImages implements driver.ImageEnabler.
func (*surface) EnableImages() {
	andImages.Enable((*surface).trackImages)
	andImageLoad.Enable((*surface).load)
}

// EnableImageSizes implements driver.ImageSizeEnabler.
func (*surface) EnableImageSizes() {
	andImageSizes.Enable(func(s *surface, surfaceID uint32, it driver.MountItem) {
		go s.dispatchTo(surfaceID, imageload.Info(&it, svgdecode.ImageSize))
	})
}

// EnableCamera implements driver.CameraEnabler.
func (*surface) EnableCamera() {
	andCameras.Enable((*surface).withoutScans)
	andScanReports.Enable((*surface).scanReport)
}

// EnableDiscovery implements driver.DiscoveryEnabler.
func (*surface) EnableDiscovery() {
	andDiscoveries.Enable((*surface).discovery)
	andDiscoveryReplies.Enable((*surface).discoveryReply)
}

// EnableDiskSpace implements driver.DiskSpaceEnabler.
func (*surface) EnableDiskSpace() {
	andDiskSpaces.Enable((*surface).diskSpace)
	andDiskSpaceReplies.Enable((*surface).diskSpaceReply)
}

// EnableNowPlaying implements driver.NowPlayingEnabler.
func (*surface) EnableNowPlaying() {
	andNowPlaying.Enable((*surface).setNowPlaying)
	andNowPlayingCmd.Enable((*surface).nowPlayingCommand)
}

// EnableAudio implements driver.AudioEnabler.
func (*surface) EnableAudio() {
	andAudioStage.Enable((*surface).stageAudio)
	andAudioLimit.Enable(func(s *surface, surfaceID uint32, b *driver.MountBatch) *driver.MountBatch {
		return s.soundVoices.limit(surfaceID, withoutAudioLatencyReads(b, func(ev driver.Event) { s.dispatchTo(surfaceID, ev) }))
	})
	andAudioReport.Enable((*surface).audioReport)
	andAudioOutReport.Enable((*surface).audioOutputReport)
}

// EnableSensors implements driver.SensorEnabler.
func (*surface) EnableSensors() {
	andSensors.Enable(func(s *surface, payload []byte) {
		s.sensorReports.receive(payload, s.engine.Dispatch)
	})
}

// EnableFilePickers implements driver.FilePickerEnabler.
func (*surface) EnableFilePickers() {
	andOpenDir.Enable((*surface).openDirectory)
	andReleaseDir.Enable((*surface).releaseDirectory)
	andPickFolders.Enable((*surface).pickFolders)
	andFolderReply.Enable((*surface).folderReply)
}

func (*overlay) EnableImages()      { (*surface)(nil).EnableImages() }
func (*overlay) EnableImageSizes()  { (*surface)(nil).EnableImageSizes() }
func (*overlay) EnableCamera()      { (*surface)(nil).EnableCamera() }
func (*overlay) EnableDiscovery()   { (*surface)(nil).EnableDiscovery() }
func (*overlay) EnableDiskSpace()   { (*surface)(nil).EnableDiskSpace() }
func (*overlay) EnableNowPlaying()  { (*surface)(nil).EnableNowPlaying() }
func (*overlay) EnableAudio()       { (*surface)(nil).EnableAudio() }
func (*overlay) EnableSensors()     { (*surface)(nil).EnableSensors() }
func (*overlay) EnableFilePickers() { (*surface)(nil).EnableFilePickers() }
