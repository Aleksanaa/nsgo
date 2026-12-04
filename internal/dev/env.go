//go:build nsgodev

package dev

import (
	"net/url"
	"os"
)

// devEnv is nsgo.yaml's dev.env as a URL query, set with -ldflags -X for the targets nsgo dev cannot start with an environment: a phone, the Android emulator and the web.
var devEnv = ""

// init sets devEnv's variables before the app's own packages initialize, as nsgo dev's environment would have, leaving any the process already has.
func init() { setDevEnv(devEnv) }

func setDevEnv(query string) {
	values, err := url.ParseQuery(query)
	if err != nil {
		return
	}
	for name, v := range values {
		if _, ok := os.LookupEnv(name); !ok && len(v) > 0 {
			os.Setenv(name, v[0])
		}
	}
}
