//go:build !nsgo_noupdates

package updates

// built is false in a build of the none channel (nsgo_noupdates), which the nsgo tool tags so: such an app has nothing to check (Checks), so the build links none of its updater or schedule.
const built = true
