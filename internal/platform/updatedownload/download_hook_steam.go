//go:build nsgo_steam

package updatedownload

// Enable is a no-op in Steam builds, where Steam owns updates.
func Enable() {}
