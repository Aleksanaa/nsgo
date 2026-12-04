package driver

import "time"

// UpdateManaged identifies who updates this installed copy, without a feed request.
type UpdateManaged uint8

const (
	UpdateManagedUnavailable UpdateManaged = iota
	UpdateManagedSelf
	UpdateManagedPage
	UpdateManagedDevelopment
	UpdateManagedChannel
	UpdateManagedStore
)

// UpdaterState is the updater's latest snapshot. NativePreferences means the platform updater owns persistence and the schedule; otherwise package updater does. Channel is the release channel the user opted into, "" for the default stream, where the platform updater keeps it (Sparkle and WinSparkle). CheckInterval is how long the app's own scheduler leaves between background checks, 0 for a day.
type UpdaterState struct {
	Managed                             UpdateManaged
	Store                               string
	NativePreferences                   bool
	AutomaticChecks, AutomaticDownloads bool
	Channel                             string
	Available, Notes                    string
	LastCheck                           time.Time
	CheckInterval                       time.Duration
}

// UpdatePreference changes one preference through ItemCheckForUpdates instead of checking the feed. Nil leaves that preference alone.
type UpdatePreference struct {
	AutomaticChecks, AutomaticDownloads *bool
	Channel                             *string
}

// UpdateRequest narrows the releases an ItemCheckForUpdates may offer, for a backend that reads the appcast itself (Linux and Android): Channel is the release channel the user opted into, "" for the default stream only, and Phased applies the appcast's phased rollouts to the installation RolloutID identifies, as a background check does and a manual one does not.
type UpdateRequest struct {
	Channel   string
	Phased    bool
	RolloutID uint32
}
