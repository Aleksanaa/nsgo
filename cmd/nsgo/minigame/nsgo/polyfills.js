// What Go's packages reach for on the web that a mini game's global object lacks, installed on g, the global object Go runs in, after the module is instantiated and before Go starts (minigame.js). install is the one place they are added: fetch, Headers and AbortController over the host's request, WebSocket over its connectSocket and AudioContext over its WebAudioContext each go here as a member of g, built from host.api.
//
// None is installed yet: until they are, net/http, a WebSocket and Web Audio fail in a mini game as they do in a mini program.

'use strict'

/** Installs the polyfills on g from host (minigame.js's gameHost) and returns g. */
// eslint-disable-next-line no-unused-vars
function install(g, host) {
  return g
}

module.exports = { install }
