// What Go's packages reach for on the web that a mini game's global object lacks, installed on g, the global object Go runs in, after the module is instantiated and before Go starts (minigame.js), as net/http reads fetch when its package initializes. install is the one place they are added, each as a member of g built from host.api: fetch, Headers, AbortController, AbortSignal and WebSocket over the host's request and connectSocket (net.js). Audio needs none: Go calls the host's audio objects through nsgoMP.api (minigame_audio.go).

'use strict'

const net = require('./net.js')

/** Installs the polyfills on g from host (minigame.js's gameHost) and returns g. */
function install(g, host) {
  net.install(g, host.api)
  return g
}

module.exports = { install }
