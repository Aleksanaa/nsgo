// NSGo's runtime in a mini game: it loads the app's WebAssembly (the engine and the app, in Go, tagged nsgominigame) with Go's wasm_exec.js after its subpackage, gives Go the bridge it calls (nsgoMP, as in mini programs) and the screen canvas Go paints every view on, and hands the host's frames, touches, keyboard, show and hide and resizes back to Go.
//
// A mini game has no pages and no DOM: Go runs in a global object of its own, g, built as the mini programs' runtime.js builds it, and polyfills.js adds what Go's packages reach for on the web before Go starts.
//
// Everything the host provides comes through host, so tests run it with stand-ins.

'use strict'

const goExec = require('./wasm_exec.js')
const config = require('./config.js')
const { globalOf, apiOf } = require('./api.js')
const { instantiate, osOf, deviceModelOf, goGlobal, TextEncoder, TextDecoder } = require('./runtime.js')
const signin = require('./signin.js')
const { updateManager } = require('./updates.js')
const pixels = require('./pixels.js')
const random = require('./random.js')
const polyfills = require('./polyfills.js')

// Where each platform loads WebAssembly from the code package.
const LOADERS = {
  wechat: ['WXWebAssembly'],
  douyin: ['TTWebAssembly', 'WebAssembly'],
}

/** The platform's APIs as the mini programs' Go code calls them: a mini game's canvases stand in for the offscreen canvases and their images that mini programs create. */
function gameAPI(base) {
  const api = Object.create(base)
  if (typeof base.createOffscreenCanvas !== 'function') {
    // Every canvas a mini game creates after its first, the screen, is offscreen.
    api.createOffscreenCanvas = (o = {}) => {
      const canvas = base.createCanvas()
      canvas.width = o.width || 1
      canvas.height = o.height || 1
      return canvas
    }
  }
  const create = api.createOffscreenCanvas
  api.createOffscreenCanvas = (o) => {
    const canvas = create.call(base, o)
    if (canvas && typeof canvas.createImage !== 'function' && typeof base.createImage === 'function') {
      canvas.createImage = () => base.createImage()
    }
    return canvas
  }
  return api
}

/** The mini game's APIs the runtime uses. */
function gameHost(platform = config.platform || 'wechat') {
  const api = gameAPI(apiOf(platform, globalOf(platform)))
  // The first canvas a mini game creates is the screen.
  const screen = api.createCanvas()
  const measuring = api.createOffscreenCanvas({ type: '2d', width: 1, height: 1 }).getContext('2d')
  /* global requestAnimationFrame, cancelAnimationFrame */
  const raf = typeof requestAnimationFrame === 'function' ? requestAnimationFrame : (f) => setTimeout(() => f(Date.now()), 16)
  const caf = typeof cancelAnimationFrame === 'function' ? cancelAnimationFrame : (t) => clearTimeout(t)
  return {
    api,
    screen,
    instantiate: (path, imports) => instantiate(LOADERS[platform] || LOADERS.wechat, path, imports),
    loadSubpackage: (name) =>
      new Promise((resolve, reject) => {
        if (!api.loadSubpackage) return resolve()
        api.loadSubpackage({ name, success: resolve, fail: reject })
      }),
    subpackages: () => declaredSubpackages(api),
    exists(path) {
      try {
        api.getFileSystemManager().accessSync(path)
        return true
      } catch (e) {
        return false
      }
    },
    measure(font, text, lang) {
      measuring.font = font
      if ('lang' in measuring) measuring.lang = lang || 'inherit'
      return measuring.measureText(text).width
    },
    measureMetrics(font, lang) {
      measuring.font = font
      if ('lang' in measuring) measuring.lang = lang || 'inherit'
      const cap = measuring.measureText('H')
      const small = measuring.measureText('x')
      const asc = cap && cap.fontBoundingBoxAscent
      const desc = cap && cap.fontBoundingBoxDescent
      if (!(asc > 0) || !(desc >= 0)) return null
      return [asc, desc, (small && small.actualBoundingBoxAscent) || 0, (cap && cap.actualBoundingBoxAscent) || 0]
    },
    device: () => gameDevice(api),
    random: random.hostSource(api, globalCrypto()),
    now: () => Date.now(),
    setTimeout: (f, ms) => setTimeout(f, ms),
    clearTimeout: (t) => clearTimeout(t),
    requestFrame: (f) => raf(f),
    cancelFrame: (t) => caf(t),
    on(name, f) {
      if (typeof api[name] === 'function') api[name](f)
    },
  }
}

/** The host's own standard crypto object, if its global has one. */
function globalCrypto() {
  /* global crypto */
  return typeof crypto !== 'undefined' ? crypto : undefined
}

/** The subpackages game.json declares besides the module's, as nsgo-dev/game's packing adds them: [{ name, root }]. A host that cannot read the file has none. */
function declaredSubpackages(api) {
  let game
  try {
    game = JSON.parse(api.getFileSystemManager().readFileSync('game.json', 'utf8'))
  } catch (e) {
    return []
  }
  const list = (game && (game.subpackages || game.subPackages)) || []
  return list
    .filter((s) => s && typeof s.root === 'string' && s.name !== config.subpackage && s.root.replace(/\/$/, '') !== config.subpackage)
    .map((s) => ({ name: s.name || s.root, root: s.root.replace(/\/?$/, '/') }))
}

/** The folders asset: paths are read from, in order: the main package's resources/, then each subpackage's. */
function resourceRoots(subpackages) {
  const roots = ['/resources/', 'resources/']
  for (const s of subpackages) roots.push(s.root + 'resources/')
  return roots
}

/** What Go reads of the screen and the device (miniprogram.go's environment): the screen's size, the safe area within it, the appearance and the system. A mini game fills the screen, so the safe area is the screen's. */
function gameDevice(api) {
  const win = api.getWindowInfo ? api.getWindowInfo() : api.getSystemInfoSync()
  const base = api.getAppBaseInfo ? api.getAppBaseInfo() : api.getSystemInfoSync()
  const dev = api.getDeviceInfo ? api.getDeviceInfo() : api.getSystemInfoSync()
  const width = win.windowWidth || win.screenWidth
  const height = win.windowHeight || win.screenHeight
  const safe = win.safeArea || { top: 0, left: 0, right: width, bottom: height }
  return {
    width,
    height,
    pixelRatio: win.pixelRatio || 2,
    dark: base.theme === 'dark',
    fontScale: base.fontSizeScaleFactor || 1,
    language: base.language || 'zh_CN',
    os: osOf(dev.platform, dev.system),
    deviceModel: deviceModelOf(dev),
    osVersion: String(dev.system || '').replace(/^[^0-9]*/, ''),
    tablet: Math.min(win.screenWidth || width, win.screenHeight || height) >= 600,
    safeTop: Math.max(0, safe.top || 0),
    safeLeft: Math.max(0, safe.left || 0),
    safeRight: Math.max(0, width - (safe.right || width)),
    safeBottom: Math.max(0, height - (safe.bottom || height)),
    pointer: 'coarse',
    audio: typeof api.createInnerAudioContext === 'function',
    webAudio: typeof api.createWebAudioContext === 'function',
  }
}

/** A touch event's fingers as Go reads them: [id, x, y] each, in screen points. */
function fingers(list) {
  const out = []
  for (let i = 0; list && i < list.length; i++) {
    const t = list[i]
    out.push([t.identifier, t.clientX != null ? t.clientX : t.pageX, t.clientY != null ? t.clientY : t.pageY])
  }
  return out
}

/** Sizes the screen canvas in pixels for the device. */
function sizeScreen(screen, d) {
  const w = Math.round(d.width * d.pixelRatio)
  const h = Math.round(d.height * d.pixelRatio)
  if (screen.width !== w) screen.width = w
  if (screen.height !== h) screen.height = h
}

/** Starts the game; resolves to the running game (stop). */
function start(host = gameHost()) {
  let stopped = false
  let frame = null
  let ready
  const started = new Promise((resolve) => (ready = resolve))
  const subpackages = host.subpackages()
  const roots = resourceRoots(subpackages)
  const assetPaths = {}
  sizeScreen(host.screen, host.device())
  const bridge = {
    // Set by Go: event(name, id, ...).
    event: null,
    api: host.api,
    canSignIn: signin.available(config.platform, host.api),
    signIn: (options) => signin.signIn(config.platform, host.api, options),
    canSpeak: false,
    updates: updateManager(['none', 'steam'].includes(config.env?.NSGO_UPDATE_CHANNEL) ? null : host.api),
    pixelImages: false,
    pixelCanvas: (bytes, width, height) => pixels.offscreen(host.api, bytes, width, height),
    ready: () => ready(),
    device: () => host.device(),
    measure: (font, text, lang) => host.measure(font, text, lang),
    measureMetrics: (font, lang) => host.measureMetrics(font, lang),
    navigationColors() {},
    // A mini game has no render layer to hand operations to.
    submit() {},
    tick() {
      if (frame != null || stopped) return
      frame = host.requestFrame(() => {
        frame = null
        if (!stopped && bridge.event) bridge.event('frame', 0)
      })
    },
    // Mini games only.
    screen: host.screen,
    resourceRoots: roots,
    /** The package path an asset: path's file is at: the first root that has it, else the main package's. */
    assetPath(path) {
      if (assetPaths[path] == null) {
        const found = roots.slice(1).find((root) => host.exists(root + path))
        assetPaths[path] = (found || 'resources/') + path
      }
      return assetPaths[path]
    },
    createImage: () => host.api.createImage(),
    showKeyboard: (options) => host.api.showKeyboard && host.api.showKeyboard(options),
    updateKeyboard: (options) => host.api.updateKeyboard && host.api.updateKeyboard(options),
    hideKeyboard: () => host.api.hideKeyboard && host.api.hideKeyboard({}),
    /** Loads the font file at path (the user's data folder or the package); the family the host loaded it as, or null. */
    loadFont: (path) => (typeof host.api.loadFont === 'function' ? host.api.loadFont(path) || null : null),
  }
  const generator = random.createGenerator()
  let stopSeeding = null
  const g = goGlobal(host, bridge, generator)
  goExec(g, TextEncoder, TextDecoder, g.performance, g.crypto, { Instance: Object })
  const go = new g.Go()
  go.env = Object.assign({}, config.env, { NSGO_WASM: 'nsgoWasm' })
  const send = (...args) => {
    if (!stopped && bridge.event) bridge.event(...args)
  }
  return random
    .seed(generator, host.random, host)
    .then((stop) => (stopSeeding = stop))
    .then(() => host.loadSubpackage(config.subpackage))
    .then(() => Promise.all(subpackages.map((s) => host.loadSubpackage(s.name))))
    .then(() => host.instantiate(config.wasm, go.importObject))
    .then((result) => {
      polyfills.install(g, host)
      go.run(result.instance || result).catch((err) => console.error('nsgo: the game stopped', err))
      return started
    })
    .then(() => {
      const touch = (phase) => (e) => send('gtouch', 0, phase, fingers(e.changedTouches), fingers(e.touches))
      host.on('onTouchStart', touch(0))
      host.on('onTouchMove', touch(1))
      host.on('onTouchEnd', touch(2))
      host.on('onTouchCancel', touch(3))
      host.on('onKeyboardInput', (e) => send('kbinput', 0, String((e && e.value) || '')))
      host.on('onKeyboardConfirm', (e) => send('kbconfirm', 0, String((e && e.value) || '')))
      host.on('onKeyboardComplete', (e) => send('kbcomplete', 0, String((e && e.value) || '')))
      host.on('onThemeChange', () => send('device', 0))
      host.on('onWindowResize', () => {
        sizeScreen(host.screen, host.device())
        send('device', 0)
      })
      host.on('onShow', () => send('lifecycle', 0, true))
      host.on('onHide', () => send('lifecycle', 0, false))
      return {
        stop() {
          stopped = true
          if (typeof bridge.closeUpdates === 'function') bridge.closeUpdates()
          if (stopSeeding) stopSeeding()
          if (frame != null) host.cancelFrame(frame)
        },
      }
    })
}

module.exports = { start, gameHost, gameAPI, gameDevice, declaredSubpackages, resourceRoots, fingers }
