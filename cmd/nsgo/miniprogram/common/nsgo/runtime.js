// NSGo's runtime in the mini program's logic layer: it loads the app's
// WebAssembly (the engine and the app, in Go) with Go's wasm_exec.js,
// gives Go the bridge it calls (nsgoMP: measure, submit, tick, device),
// applies each batch to the tree the page draws (tree.js) and hands the
// user's taps, touches, scrolls and edits back to Go.
//
// The mini program has neither globalThis's browser objects nor
// WebAssembly: Go runs in a global object of its own, g, holding what
// syscall/js and wasm_exec.js reach, and calls the platform's APIs
// through the bridge's api, which api.js gives WeChat's shape.
//
// Everything the mini program provides comes through host, so tests run
// it with stand-ins.

'use strict'

const { Tree } = require('./tree.js')
const pixels = require('./pixels.js')
const canvases = require('./canvases.js')
const signin = require('./signin.js')
const hostAPIs = require('./host.js')
const { createSpeaker } = require('./speak.js')
const goExec = require('./wasm_exec.js')
const config = require('./config.js')
const { globalOf, apiOf } = require('./api.js')
const { updateManager } = require('./updates.js')
const drawAtlas = require('./atlas.js')
const random = require('./random.js')

// Where each platform loads WebAssembly from the code package: its own
// object, as WeChat's WXWebAssembly, then the standard one.
const LOADERS = {
  wechat: ['WXWebAssembly'],
  qq: ['QQWebAssembly', 'WebAssembly'],
  douyin: ['TTWebAssembly', 'WebAssembly'],
  alipay: ['WebAssembly'],
}

function utf8Encode(text) {
  const out = []
  for (let i = 0; i < text.length; i++) {
    let cp = text.charCodeAt(i)
    if (cp >= 0xd800 && cp < 0xdc00 && i + 1 < text.length) {
      const lo = text.charCodeAt(i + 1)
      if (lo >= 0xdc00 && lo < 0xe000) {
        cp = 0x10000 + ((cp - 0xd800) << 10) + (lo - 0xdc00)
        i++
      }
    }
    if (cp < 0x80) out.push(cp)
    else if (cp < 0x800) out.push(0xc0 | (cp >> 6), 0x80 | (cp & 0x3f))
    else if (cp < 0x10000) out.push(0xe0 | (cp >> 12), 0x80 | ((cp >> 6) & 0x3f), 0x80 | (cp & 0x3f))
    else out.push(0xf0 | (cp >> 18), 0x80 | ((cp >> 12) & 0x3f), 0x80 | ((cp >> 6) & 0x3f), 0x80 | (cp & 0x3f))
  }
  return new Uint8Array(out)
}

function utf8Decode(bytes) {
  let out = ''
  let chunk = []
  for (let i = 0; i < bytes.length; ) {
    const b = bytes[i++]
    let cp
    if (b < 0x80) cp = b
    else if (b < 0xe0) cp = ((b & 0x1f) << 6) | (bytes[i++] & 0x3f)
    else if (b < 0xf0) cp = ((b & 0x0f) << 12) | ((bytes[i++] & 0x3f) << 6) | (bytes[i++] & 0x3f)
    else cp = ((b & 0x07) << 18) | ((bytes[i++] & 0x3f) << 12) | ((bytes[i++] & 0x3f) << 6) | (bytes[i++] & 0x3f)
    if (cp >= 0x10000) {
      cp -= 0x10000
      chunk.push(0xd800 + (cp >> 10), 0xdc00 + (cp & 0x3ff))
    } else chunk.push(cp)
    if (chunk.length >= 4096) {
      out += String.fromCharCode.apply(null, chunk)
      chunk = []
    }
  }
  return out + String.fromCharCode.apply(null, chunk)
}

class TextEncoder {
  encode(text = '') {
    return utf8Encode(text)
  }
  encodeInto(text, dest) {
    const bytes = utf8Encode(text)
    const n = Math.min(bytes.length, dest.length)
    dest.set(bytes.subarray(0, n))
    return { read: text.length, written: n }
  }
}

class TextDecoder {
  // Go hands it DataViews of its memory.
  decode(bytes) {
    if (!bytes) return ''
    if (bytes instanceof ArrayBuffer) return utf8Decode(new Uint8Array(bytes))
    return utf8Decode(new Uint8Array(bytes.buffer, bytes.byteOffset, bytes.byteLength))
  }
}

/** The mini program's APIs the runtime uses. */
function mpHost(platform = config.platform || 'wechat') {
  const api = apiOf(platform, globalOf(platform))
  const canvas = api.createOffscreenCanvas({ type: '2d', width: 1, height: 1 })
  const context = canvas.getContext('2d')
  // network is the last state the host reported; an event sets it before the next snapshot reads it.
  const network = { state: undefined }
  return {
    api,
    network,
    instantiate: (path, imports) => instantiate(LOADERS[platform] || LOADERS.wechat, path, imports),
    loadSubpackage: (name) =>
      new Promise((resolve, reject) => {
        if (!api.loadSubpackage) return resolve()
        api.loadSubpackage({ name, success: resolve, fail: reject })
      }),
    measure(font, text, lang) {
      context.font = font
      if ('lang' in context) context.lang = lang || 'inherit'
      return context.measureText(text).width
    },
    measureMetrics(font, lang) {
      context.font = font
      if ('lang' in context) context.lang = lang || 'inherit'
      const cap = context.measureText('H')
      const small = context.measureText('x')
      const asc = cap && cap.fontBoundingBoxAscent
      const desc = cap && cap.fontBoundingBoxDescent
      if (!(asc > 0) || !(desc >= 0)) return null
      return [asc, desc, (small && small.actualBoundingBoxAscent) || 0, (cap && cap.actualBoundingBoxAscent) || 0]
    },
    device: () => device(api, network.state),
    // The secure random source crypto.getRandomValues is seeded from (random.js), null where the host has none.
    random: random.hostSource(api, globalCrypto()),
    now: () => Date.now(),
    setTimeout: (f, ms) => setTimeout(f, ms),
    clearTimeout: (t) => clearTimeout(t),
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

/** The text of a host's failure: its errMsg, an Error's message, or the value itself. */
function errorText(err) {
  return String((err && (err.errMsg || err.message)) || err)
}

/**
 * The resource subpackages nsgo.yaml's miniprogram.subpackages or minigame.subpackages lays out (config.subpackages, config.assets: the subpackage each moved resource is in, by its path under resources/): where an asset: path's file is (prefixed with prefix, '/' in mini programs for component templates), and each subpackage loaded once whoever asks, from preload before Go starts or from Go's first read of one of its files. A load that fails is forgotten, so the next read tries again.
 */
function resourcePackages(host, subpackages = [], assets = {}, prefix = '') {
  const byName = {}
  for (const s of subpackages) byName[s.name] = s
  const loads = {}
  const loaded = new Set()
  const folder = (path) => {
    const s = byName[assets[path]]
    return s ? s.root + 'resources/' : 'resources/'
  }
  const load = (name, onProgress) => {
    if (!loads[name]) {
      loads[name] = host.loadSubpackage(name, onProgress).then(
        () => {
          loaded.add(name)
        },
        (err) => {
          delete loads[name]
          throw err
        },
      )
    }
    return loads[name]
  }
  return {
    load,
    /** The package path of an asset: path's file. */
    path: (path) => prefix + folder(path) + path,
    /** The folders to read an asset: path from, with and without a leading slash, as hosts differ. */
    roots: (path) => ['/' + folder(path), folder(path)],
    /** The subpackage to load before an asset: path can be read, or null. */
    pending: (path) => {
      const name = assets[path]
      return name && byName[name] && !loaded.has(name) ? name : null
    },
  }
}

/** The global object name names, as mini programs run no code they
 * build, Function('return this') included. */
function loader(name) {
  /* global WXWebAssembly, QQWebAssembly, TTWebAssembly */
  switch (name) {
    case 'WXWebAssembly':
      return typeof WXWebAssembly !== 'undefined' ? WXWebAssembly : undefined
    case 'QQWebAssembly':
      return typeof QQWebAssembly !== 'undefined' ? QQWebAssembly : undefined
    case 'TTWebAssembly':
      return typeof TTWebAssembly !== 'undefined' ? TTWebAssembly : undefined
  }
  return typeof WebAssembly !== 'undefined' ? WebAssembly : undefined
}

/** Instantiates the module at path, in the code package, with the first
 * of loaders, the names of global objects, that takes it. When none does,
 * it rejects with the first loader's error, the platform's own (Douyin's
 * TTWebAssembly), not the standard WebAssembly's refusal of a path. */
function instantiate(loaders, path, imports) {
  const found = loaders.map(loader).filter((l) => l && typeof l.instantiate === 'function')
  let i = 0
  let first = null
  const next = (error) => {
    if (error !== undefined && first === null) first = error
    if (i >= found.length) {
      return Promise.reject(first || new Error('nsgo: this mini program loads no WebAssembly (' + loaders.join(', ') + ')'))
    }
    return Promise.resolve()
      .then(() => found[i++].instantiate(path, imports))
      .catch(next)
  }
  return next()
}

/** networkOf maps a host's network status to the environment's: online says the host reports a route, and expensive says the type is metered. undefined leaves the state unknown. Alipay's getNetworkType answers networkAvailable instead of isConnected, and NOTREACHABLE instead of none. */
function networkOf(e) {
  if (!e) return undefined
  let type = String(e.networkType || '').toLowerCase()
  if (type === 'notreachable') type = 'none'
  const connected = typeof e.isConnected === 'boolean' ? e.isConnected : typeof e.networkAvailable === 'boolean' ? e.networkAvailable : undefined
  const known = type !== '' && type !== 'unknown'
  if (!known && connected === undefined) return undefined
  const online = connected !== undefined ? connected : type !== 'none'
  const metered = known && type !== 'none' && type !== 'wifi' && type !== 'ethernet'
  return { online, expensive: online && metered }
}

/** Follows the host's network status into host.network.state, from getNetworkType at start and onNetworkStatusChange after, sending 'device' on each report so Go reads the next snapshot; returns the function that stops following. Shared by mini programs and mini games (minigame.js). */
function followNetwork(host, send) {
  const network = host.network || (host.network = { state: undefined })
  let changed = false
  const apply = (e) => {
    // Alipay wraps some events in detail, as it does the keyboard's.
    const state = networkOf(e && e.detail ? e.detail : e)
    if (state === undefined) return
    changed = true
    network.state = state
    send('device', 0)
  }
  host.on('onNetworkStatusChange', apply)
  // A change that arrives before getNetworkType answers is newer than its answer.
  if (host.api && typeof host.api.getNetworkType === 'function') host.api.getNetworkType({ success: (e) => { if (!changed) apply(e) } })
  return () => {
    if (host.api && typeof host.api.offNetworkStatusChange === 'function') host.api.offNetworkStatusChange(apply)
  }
}

/** What Go reads of the page and the device (miniprogram.go's
 * environment): the page's size, the safe area within it, the
 * appearance and the system. */
function device(api, network) {
  const win = api.getWindowInfo ? api.getWindowInfo() : api.getSystemInfoSync()
  const base = api.getAppBaseInfo ? api.getAppBaseInfo() : api.getSystemInfoSync()
  const dev = api.getDeviceInfo ? api.getDeviceInfo() : api.getSystemInfoSync()
  const safe = win.safeArea || { top: 0, left: 0, right: win.windowWidth, bottom: win.screenHeight }
  // The page starts under the platform's navigation bar, or at the
  // screen's top with a custom one, whose capsule button the app keeps
  // clear of.
  let top = 0
  const pageTop = win.screenHeight - win.windowHeight
  if (config.customNavigation) {
    const menu = api.getMenuButtonBoundingClientRect ? api.getMenuButtonBoundingClientRect() : null
    const status = win.statusBarHeight || safe.top || 0
    top = menu && menu.bottom ? menu.bottom + (menu.top - status) : status
  }
  const os = osOf(dev.platform, dev.system)
  const deviceModel = deviceModelOf(dev)
  const snapshot = {
    width: win.windowWidth,
    height: win.windowHeight,
    pixelRatio: win.pixelRatio || 2,
    dark: base.theme === 'dark',
    fontScale: base.fontSizeScaleFactor || 1,
    language: base.language || 'zh_CN',
    os,
    deviceModel,
    osVersion: String(dev.system || '').replace(/^[^0-9]*/, ''),
    tablet: (dev.deviceOrientation && Math.min(win.screenWidth, win.screenHeight) >= 600) || false,
    safeTop: top,
    safeLeft: Math.max(0, safe.left || 0),
    safeRight: Math.max(0, win.windowWidth - (safe.right || win.windowWidth)),
    safeBottom: Math.max(0, win.windowHeight + pageTop - (safe.bottom || win.screenHeight)),
  }
  // A host without the API leaves the state out, so Go keeps its fallback.
  if (network) snapshot.network = network
  return snapshot
}

/** The device's model from getDeviceInfo(), with its brand once: some hosts already include the brand in their model, and a platform that supplies only a brand gives no model. */
function deviceModelOf(dev) {
  const brand = typeof dev.brand === 'string' ? dev.brand.trim() : ''
  const model = typeof dev.model === 'string' ? dev.model.trim() : ''
  return !model ? '' : !brand || model.toLowerCase().startsWith(brand.toLowerCase()) ? model : brand + ' ' + model
}

/** NSGo's OS of getDeviceInfo()'s platform (ios, android, ohos, mac,
 * windows, in any case; devtools, whose system names the simulated
 * device's). */
function osOf(platform = '', system = '') {
  platform = String(platform).toLowerCase()
  const name = platform === 'devtools' ? String(system).split(' ')[0].toLowerCase() : platform
  if (name === 'android' || name === 'ohos') return 'android'
  if (name === 'mac' || name === 'macos') return 'macos'
  if (name === 'windows') return 'windows'
  return 'ios'
}

/** The global object Go runs in; its crypto is generator, seeded before Go runs. */
function goGlobal(host, bridge, generator) {
  const started = Date.now()
  const g = {
    Object,
    Array,
    ArrayBuffer,
    DataView,
    Uint8Array,
    Uint8ClampedArray,
    Int8Array,
    Uint16Array,
    Int16Array,
    Uint32Array,
    Int32Array,
    Float32Array,
    Float64Array,
    Date,
    JSON,
    Math,
    Promise,
    Error,
    String,
    Number,
    Boolean,
    console,
    TextEncoder,
    TextDecoder,
    setTimeout: (f, ms) => host.setTimeout(f, ms),
    clearTimeout: (t) => host.clearTimeout(t),
    performance: { now: () => Date.now() - started },
    crypto: { getRandomValues: (a) => generator.getRandomValues(a) },
    nsgoMP: bridge,
    nsgoWasm: { drawAtlas },
  }
  g.globalThis = g
  return g
}

/**
 * Starts the app in page, a Page whose data has root and ov; resolves to
 * the running app (event, stop).
 */
function start(page, host = mpHost()) {
  const tree = new Tree()
  let flushQueued = false
  let stopped = false
  let frameTimer = null
  const flush = () => {
    flushQueued = false
    if (stopped) return
    const data = tree.take()
    if (Object.keys(data).length > 0) page.setData(data)
  }
  const queueFlush = () => {
    if (!flushQueued) {
      flushQueued = true
      Promise.resolve().then(flush)
    }
  }
  let ready
  const started = new Promise((resolve) => (ready = resolve))
  const packages = resourcePackages(host, config.subpackages, config.assets, '/')
  const speaker = createSpeaker(config.platform, host.api, {
    pluginName: config.speechPlugin,
    requirePlugin: host.requirePlugin,
  })
  const bridge = {
    // Set by Go: event(name, id, ...).
    event: null,
    // The platform's APIs, as WeChat's (api.js).
    api: host.api,
    canSignIn: signin.available(config.platform, host.api),
    signIn: (options) => signin.signIn(config.platform, host.api, options),
    // The host APIs package miniprogram reaches (host.js).
    host: hostAPIs.createHost(config.platform, host.api),
    canSpeak: speaker.available,
    // Whether crypto.getRandomValues was seeded from the host's secure source (random.js), set before Go runs; Go reports it as core.Env.HasSecureRandom.
    secureRandom: false,
    speak: (req, complete) => speaker.start(req, complete),
    stopSpeaking: (id) => speaker.stop(id),
    voices: () => speaker.voices(),
    updates: updateManager(['none', 'steam'].includes(config.env?.NSGO_UPDATE_CHANNEL) ? null : host.api),
    pixelImages: config.platform === 'wechat' && typeof host.api.createSelectorQuery === 'function',
    pixelBuffer: pixels.buffer,
    showPixels: pixels.show,
    releasePixels: pixels.release,
    pixelCanvas: (bytes, width, height) => pixels.offscreen(host.api, bytes, width, height),
    // Whether canvas views draw on canvas nodes their components hand over (canvases.js) rather than as pictures.
    canvasNodes: config.platform === 'wechat' && typeof host.api.createSelectorQuery === 'function',
    canvasNode: (id) => canvases.node(id),
    /** The package path an asset: path's file is at: its subpackage's resources/ folder, else the main package's, with a leading slash for component templates. */
    assetPath: (path) => packages.path(path),
    /** The folders the asset reader reads an asset: path from. */
    assetRoots: (path) => packages.roots(path),
    /** The subpackage an asset: path is in that is not loaded yet, or null when it can be read now. */
    assetSubpackage: (path) => packages.pending(path),
    /** Loads subpackage name, once whoever asks; done(null) once it is loaded, or done with the reason it did not load. */
    loadSubpackage(name, done) {
      packages.load(name).then(
        () => done(null),
        (err) => done(errorText(err)),
      )
    },
    ready: () => ready(),
    device: () => host.device(),
    measure: (font, text, lang) => host.measure(font, text, lang),
    measureMetrics: (font, lang) => (typeof host.measureMetrics === 'function' ? host.measureMetrics(font, lang) : null),
    submit(json) {
      tree.add(JSON.parse(json))
      queueFlush()
    },
    tick() {
      if (frameTimer != null || stopped) return
      frameTimer = host.setTimeout(() => {
        frameTimer = null
        if (!stopped) bridge.event('frame', 0)
      }, 16)
    },
    navigationColors(front, back) {
      if (!config.customNavigation && host.api && host.api.setNavigationBarColor) {
        host.api.setNavigationBarColor({ frontColor: front, backgroundColor: back })
      }
    },
  }
  // Go draws a canvas on its node once the node arrives.
  canvases.listen((id) => {
    if (!stopped && bridge.event) bridge.event('cvnode', id)
  })
  const generator = random.createGenerator()
  let seeding = null
  const g = goGlobal(host, bridge, generator)
  goExec(g, TextEncoder, TextDecoder, g.performance, g.crypto, { Instance: Object })
  const go = new g.Go()
  go.env = Object.assign({}, config.env, { NSGO_WASM: 'nsgoWasm' })
  const preload = [config.subpackage].concat((config.subpackages || []).filter((s) => s.preload).map((s) => s.name))
  return random
    .seed(generator, host.random, host)
    .then((s) => {
      seeding = s
      bridge.secureRandom = s.secure
    })
    .then(() => Promise.all(preload.map((name) => packages.load(name))))
    .then(() => host.instantiate(config.wasm, go.importObject))
    .then((result) => {
      go.run(result.instance || result).catch((err) => console.error('nsgo: the app stopped', err))
      return started
    })
    .then(() => {
      const send = (...args) => {
        if (!stopped && bridge.event) bridge.event(...args)
      }
      host.on('onThemeChange', () => send('device', 0))
      host.on('onWindowResize', () => send('device', 0))
      host.on('onAppShow', () => send('lifecycle', 0, true))
      host.on('onAppHide', () => send('lifecycle', 0, false))
      const unfollowNetwork = followNetwork(host, send)
      if (config.platform === 'alipay') {
        host.on('onKeyboardHeightChange', (e) => {
          const h = e && (e.height != null ? e.height : e.detail && e.detail.height)
          const d = e && (e.duration != null ? e.duration : e.detail && e.detail.duration)
          send('keyboard', 0, Math.max(0, Number(h) || 0), Number(d) || 0.25)
        })
      }
      return {
        tree,
        /** An event of the page: its name, the view's ID, then what it carries. */
        event(name, id, ...rest) {
          if (name === 'input') tree.typed(id, rest[0])
          if (name === 'scroll') tree.scrolled(id, rest[0], rest[1])
          send(name, id, ...rest)
        },
        /** The card the page's onShareAppMessage answers. */
        shareMessage: () => bridge.host.shareMessage(),
        stop() {
          speaker.close()
          if (typeof bridge.closeUpdates === 'function') bridge.closeUpdates()
          unfollowNetwork()
          stopped = true
          if (seeding) seeding.stop()
          pixels.clear()
          canvases.clear()
          if (frameTimer != null) host.clearTimeout(frameTimer)
        },
      }
    })
}

/** Whether the app's page defines onShareAppMessage for package miniprogram's share menu (host.js's pageShares). */
function pageShares() {
  return hostAPIs.pageShares(config.platform)
}

module.exports = { start, pageShares, device, deviceModelOf, networkOf, followNetwork, osOf, instantiate, errorText, resourcePackages, utf8Encode, utf8Decode, goGlobal, TextEncoder, TextDecoder }
