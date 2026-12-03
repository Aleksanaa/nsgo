// The mini game's entry: NSGo's runtime starts the app's Go module (nsgo/minigame.js).
const { start } = require('./nsgo/minigame.js')

start().catch((err) => console.error('nsgo: the game did not start', err))
