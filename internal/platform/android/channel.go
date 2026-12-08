package android

import (
	"os"
	"strings"
)

// installChannelEnv is the environment variable NsgoView sets from the APK's
// channel marker (APK Signature Scheme v2 Signing Block or manifest meta-data).
const installChannelEnv = "NSGO_INSTALL_CHANNEL"

// readInstallChannel returns the Android install channel reported by the Java
// runtime, or "" when unstamped.
func readInstallChannel() string {
	return strings.TrimSpace(os.Getenv(installChannelEnv))
}
