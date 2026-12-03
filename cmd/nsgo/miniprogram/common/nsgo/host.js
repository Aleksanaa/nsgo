// The host APIs NSGo's package miniprogram reaches in a mini program or a mini game (nsgoMP.host): launch options, sharing, hosted data and the friend ranking, ads, virtual payments, subscribe messages and the game club button, with each platform's names, options and answers made one shape for Go.
//
// What a platform's documentation does not list stays out of apis even where its object has a function of the name, so Go answers ErrUnsupported rather than calling an API whose shape nobody checked. The documents each call follows are cited in docs/architecture/miniprogram.md (Host APIs).

'use strict'

/** The bits of apis, as internal/driver's MiniProgramAPI. */
const API = {
  launch: 1,
  share: 2,
  shareMenu: 4,
  shareTicket: 8,
  cloudStorage: 16,
  ranking: 32,
  rewardedAd: 64,
  interstitialAd: 128,
  bannerAd: 256,
  payment: 512,
  subscribe: 1024,
  gameClub: 2048,
}

/** The functions each API needs on the platform's object, by platform and by mini game or mini program, as their documentation lists them. */
const DOCUMENTED = {
  wechat: {
    game: {
      launch: ['getLaunchOptionsSync', 'onShow'],
      share: ['shareAppMessage'],
      shareMenu: ['onShareAppMessage', 'showShareMenu'],
      shareTicket: ['getShareInfo'],
      cloudStorage: ['setUserCloudStorage'],
      ranking: ['getOpenDataContext'],
      rewardedAd: ['createRewardedVideoAd'],
      interstitialAd: ['createInterstitialAd'],
      bannerAd: ['createBannerAd'],
      payment: ['requestMidasPayment'],
      subscribe: ['requestSubscribeMessage'],
      gameClub: ['createGameClubButton'],
    },
    program: {
      launch: ['getLaunchOptionsSync', 'onAppShow'],
      shareMenu: ['showShareMenu', 'hideShareMenu'],
      shareTicket: ['getShareInfo'],
      rewardedAd: ['createRewardedVideoAd'],
      interstitialAd: ['createInterstitialAd'],
      payment: ['requestVirtualPayment'],
      subscribe: ['requestSubscribeMessage'],
    },
  },
  douyin: {
    game: {
      launch: ['getLaunchOptionsSync', 'onShow'],
      share: ['shareAppMessage'],
      shareMenu: ['onShareAppMessage', 'showShareMenu'],
      cloudStorage: ['setUserCloudStorage'],
      ranking: ['getOpenDataContext'],
      rewardedAd: ['createRewardedVideoAd'],
      interstitialAd: ['createInterstitialAd'],
      bannerAd: ['createBannerAd'],
      payment: ['requestGamePayment'],
      subscribe: ['requestSubscribeMessage'],
    },
    program: {
      launch: ['getLaunchOptionsSync', 'onAppShow'],
      shareMenu: ['showShareMenu', 'hideShareMenu'],
    },
  },
}

/** The APIs the host has: those platform documents for a mini game (game) or a mini program whose functions api has. The ranking needs the open data context the game declares (openData). */
function apisOf(platform, api, game, openData) {
  const table = DOCUMENTED[platform] && DOCUMENTED[platform][game ? 'game' : 'program']
  let bits = 0
  if (!table || !api) return bits
  for (const name of Object.keys(table)) {
    if (name === 'ranking' && !openData) continue
    if (table[name].every((f) => typeof api[f] === 'function')) bits |= API[name]
  }
  return bits
}

/** Whether a mini program's page defines onShareAppMessage, which the menu needs to share the app's card: on the platforms whose share menu NSGo reaches (WeChat and Douyin). QQ's and Alipay's pages leave it out, so their menus stay as the platform has them. */
function pageShares(platform) {
  return !!(DOCUMENTED[platform] && DOCUMENTED[platform].program.shareMenu)
}

/** Whether version a (major.minor.patch) is below b. */
function versionBelow(a, b) {
  const x = String(a || '').split('.').map(Number)
  const y = String(b).split('.').map(Number)
  for (let i = 0; i < y.length; i++) {
    const p = x[i] || 0
    if (p !== y[i]) return p < y[i]
  }
  return false
}

/**
 * Whether the host's menu leaves out the share item until the app asks for it, so NSGo keeps it out until then: WeChat's mini games disable it until showShareMenu, and WeChat's mini program pages show it only for a page that defines onShareAppMessage, which NSGo's page does; Douyin's mini program pages did the same below base library 2.91.0 and show it on every page from then on. Douyin's mini games are left as the platform has them.
 */
function menuOffByDefault(platform, api, game) {
  if (platform === 'wechat') return true
  if (platform !== 'douyin' || game) return false
  const info = typeof api.getSystemInfoSync === 'function' ? api.getSystemInfoSync() : null
  return !!info && versionBelow(info.SDKVersion, '2.91.0')
}

/** The error Go reads from a host's fail answer, or from what a call threw: its code (errCode, errNo or errno) and message (errMsg). */
function failure(e) {
  if (e == null) return { code: 0, message: 'failed' }
  if (typeof e === 'string') return { code: 0, message: e }
  const code = [e.errCode, e.errNo, e.errno, e.code].find((c) => typeof c === 'number')
  return { code: code || 0, message: String(e.errMsg || e.message || 'failed') }
}

/** Calls done once, with whichever answer comes first. */
function once(done) {
  let called = false
  return (...args) => {
    if (called) return
    called = true
    done(...args)
  }
}

/** Runs call(o) with success and fail answering done(error, result) once; a throw answers done too. */
function request(call, o, done, map = (r) => r) {
  done = once(done)
  try {
    call(Object.assign({}, o, { success: (r) => done(null, map(r || {})), fail: (e) => done(failure(e)) }))
  } catch (e) {
    done(failure(e))
  }
}

/** Launch or show options as Go reads them: the scene as a string (WeChat's is a number, Douyin's a string), the query as [key, value] pairs, the share ticket, the referrer's AppID and its extra data as JSON (Douyin spells it refererInfo), and the path. */
function launchOf(o) {
  o = o || {}
  const query = []
  if (o.query && typeof o.query === 'object') {
    for (const k of Object.keys(o.query)) query.push([k, o.query[k] == null ? '' : String(o.query[k])])
  }
  const ref = o.referrerInfo || o.refererInfo || {}
  let extra = ''
  if (ref.extraData != null) {
    try {
      extra = JSON.stringify(ref.extraData)
    } catch (e) {
      extra = ''
    }
  }
  return {
    scene: o.scene == null ? '' : String(o.scene),
    query,
    shareTicket: typeof o.shareTicket === 'string' ? o.shareTicket : '',
    referrerAppId: typeof ref.appId === 'string' ? ref.appId : '',
    referrerData: extra,
    path: typeof o.path === 'string' ? o.path : '',
  }
}

/** The page a mini program's share opens, with the card's query. */
const PAGE = '/pages/index/index'

/** The share card for the platform's API from Go's (title, imageUrl, templateId, query): WeChat's mini games take imageUrlId, Douyin's templateId, and a mini program's card names the page with the query. */
function shareOf(platform, game, c) {
  c = c || {}
  const out = {}
  if (c.title) out.title = c.title
  if (c.imageUrl) out.imageUrl = c.imageUrl
  if (!game) {
    out.path = PAGE + (c.query ? '?' + c.query : '')
    return out
  }
  if (c.query) out.query = c.query
  if (c.templateId) out[platform === 'douyin' ? 'templateId' : 'imageUrlId'] = c.templateId
  if (platform === 'douyin') delete out.imageUrl
  return out
}

/** Whether a host's failure is the user cancelling, by the payment codes the platforms document (-2 everywhere, and WeChat requestMidasPayment's 1 and 7) or a message that says so. */
function cancelled(e, codes = []) {
  return codes.includes(e.code) || /cancel/i.test(e.message)
}

/** Ad kinds and the function that makes each. */
const AD_MAKERS = { rewarded: 'createRewardedVideoAd', interstitial: 'createInterstitialAd', banner: 'createBannerAd' }

/**
 * The host for Go: platform ('wechat', 'douyin', ...), its API object, and whether this is a mini game and the open data context it declares (openData, a directory name or '').
 */
function createHost(platform, api, { game = false, openData = '' } = {}) {
  const apis = apisOf(platform, api, game, openData)
  const has = (name) => (apis & API[name]) !== 0
  let card = null
  let menuListening = false
  // The share item shows once the app asks: asked by ShowShareMenu, carded while OnShareRequest sets a card.
  let asked = false
  let carded = false
  const offByDefault = !!api && menuOffByDefault(platform, api, game)
  const showMenu = (withShareTicket, done) => {
    const o = platform === 'wechat' ? { withShareTicket: !!withShareTicket } : {}
    request((x) => api.showShareMenu(x), o, done)
  }
  const hideMenu = () => {
    if (typeof api.hideShareMenu !== 'function') return
    request((x) => api.hideShareMenu(x), platform === 'douyin' ? { menus: ['share'] } : {}, () => {})
  }
  // A mini program's page defines onShareAppMessage (pageShares), which on these hosts shows the share item by itself: hide it until the app asks.
  if (!game && offByDefault && pageShares(platform)) hideMenu()
  let openContext = null
  const openDataContext = () => {
    if (!openContext && has('ranking')) openContext = api.getOpenDataContext()
    return openContext
  }
  // The rewarded and interstitial ads Go ads hold, by host object: each listens once, sends a close to the owner that last showed it and an error to the one that last loaded or showed it (every owner when none has), and is destroyed with its last owner.
  const sharedAds = new Map()
  const sharedAd = (ad, kind) => {
    let s = sharedAds.get(ad)
    if (s) return s
    s = { owners: new Set(), asker: null, shower: null }
    s.onLoad = () => {
      for (const o of s.owners) o.events.load()
    }
    s.onError = (e) => {
      const f = failure(e)
      for (const o of s.asker ? [s.asker] : [...s.owners]) o.events.error(f)
    }
    // A rewarded ad's close says whether the video played to its end; WeChat's base libraries before 2.1.0 pass nothing, which their documentation reads as watched.
    s.onClose = (r) => {
      if (s.shower) s.shower.events.close(kind !== 'rewarded' || r == null || r.isEnded !== false)
    }
    ad.onLoad(s.onLoad)
    ad.onError(s.onError)
    ad.onClose(s.onClose)
    sharedAds.set(ad, s)
    return s
  }
  // A banner, one host object per Go ad, loads as it is made and has no load(): load answers with its last load or error, or waits for the first.
  const bannerAd = (ad, events, promised) => {
    const onLoad = () => events.load()
    const onError = (e) => events.error(failure(e))
    const onResize = (r) => events.resize((r && r.width) || 0, (r && r.height) || 0)
    ad.onLoad(onLoad)
    ad.onError(onError)
    if (typeof ad.onResize === 'function') ad.onResize(onResize)
    let result
    const waiting = []
    const settle = (r) => {
      result = r
      for (const f of waiting.splice(0)) f(r)
    }
    const onSettleLoad = () => settle(null)
    const onSettleError = (e) => settle(failure(e))
    ad.onLoad(onSettleLoad)
    ad.onError(onSettleError)
    return {
      load(done) {
        if (result !== undefined) return done(result)
        waiting.push(once(done))
      },
      show(done) {
        try {
          promised(ad.show(), done)
        } catch (e) {
          done(failure(e))
        }
      },
      hide() {
        if (typeof ad.hide === 'function') ad.hide()
      },
      destroy() {
        if (typeof ad.offLoad === 'function') {
          ad.offLoad(onLoad)
          ad.offLoad(onSettleLoad)
        }
        if (typeof ad.offError === 'function') {
          ad.offError(onError)
          ad.offError(onSettleError)
        }
        if (typeof ad.offResize === 'function') ad.offResize(onResize)
        if (typeof ad.destroy === 'function') ad.destroy()
      },
    }
  }
  const host = {
    apis,
    /** The platform, which Go reports as miniprogram.Current's Platform. */
    platform,
    /** The options the game or program launched with. */
    launch: () => launchOf(api.getLaunchOptionsSync()),
    /** Calls fn with the options of each return to the foreground; returns what stops it, after which fn is never called, even on a host without offShow or offAppShow, where the listener stays registered (Go releases fn). */
    onShow(fn) {
      const on = game ? 'onShow' : 'onAppShow'
      const off = game ? 'offShow' : 'offAppShow'
      let stopped = false
      const listener = (o) => {
        if (!stopped) fn(launchOf(o))
      }
      api[on](listener)
      return () => {
        stopped = true
        if (typeof api[off] === 'function') api[off](listener)
      }
    },
    /** Shares card from the app's own button: WeChat reports nothing back, so it answers done(null) once asked; Douyin answers its success or failure, a cancellation as cancelled. */
    share(c, done) {
      done = once(done)
      const o = shareOf(platform, game, c)
      if (platform === 'wechat') {
        try {
          api.shareAppMessage(o)
          done(null)
        } catch (e) {
          done(failure(e))
        }
        return
      }
      request((x) => api.shareAppMessage(x), o, (e) => done(e && Object.assign(e, { cancelled: cancelled(e) })))
    },
    /** Sets the card the host's share menu shares, null for the host's own; the first call starts answering the host's menu. A card shows the share item unless ShowShareMenu already did, and null hides it again where the host keeps it hidden until asked. */
    setShareCard(c) {
      card = c
      if (game && !menuListening && has('shareMenu')) {
        menuListening = true
        api.onShareAppMessage(() => shareOf(platform, game, card))
      }
      if (!has('shareMenu') || asked || carded === !!c) return
      carded = !!c
      if (carded) showMenu(false, () => {})
      else if (offByDefault) hideMenu()
    },
    /** What a mini program's page answers from onShareAppMessage: the app's card; without one, the page with the mini program's name on WeChat and nothing on Douyin, whose menu shows the share item on every page from base library 2.91.0 and takes the card from a page that answers one instead of the share card set in Douyin's console. */
    shareMessage: () => (card == null && platform === 'douyin' ? undefined : shareOf(platform, game, card)),
    /** Shows the share button in the host's menu, WeChat's with the group's share ticket when withShareTicket. */
    showShareMenu(withShareTicket, done) {
      asked = true
      showMenu(withShareTicket, (e) => done(e))
    },
    /** The encrypted data of a group's share ticket, for the app's server to decrypt. */
    shareInfo(ticket, done) {
      request((x) => api.getShareInfo(x), { shareTicket: ticket }, done, (r) => ({ encryptedData: r.encryptedData || '', iv: r.iv || '', cloudID: r.cloudID || '' }))
    },
    /** Writes the user's hosted key-value data: pairs is [[key, value], ...]. */
    setCloudStorage(pairs, done) {
      const list = pairs.map(([key, value]) => ({ key, value }))
      request((x) => api.setUserCloudStorage(x), { KVDataList: list }, (e) => done(e))
    },
    /** Has the open data context draw the ranking of key (a group's with ticket on WeChat) on the shared canvas, sized width × height pixels, ratio pixels to a point, dark or light. */
    ranking(o) {
      const ctx = openDataContext()
      if (!ctx) return false
      const canvas = ctx.canvas
      if (canvas && o.width > 0 && o.height > 0) {
        if (canvas.width !== o.width) canvas.width = o.width
        if (canvas.height !== o.height) canvas.height = o.height
      }
      ctx.postMessage({ nsgo: 'ranking', key: String(o.key), ticket: String(o.ticket || ''), width: o.width, height: o.height, ratio: o.ratio, dark: !!o.dark })
      return true
    },
    /** The canvas the open data context draws on, which the screen painter draws as the ranking's picture, or null. */
    sharedCanvas() {
      const ctx = openDataContext()
      return (ctx && ctx.canvas) || null
    },
    /**
     * Makes an ad of kind (rewarded, interstitial or banner) for unitId, a banner at style ({ left, top, width } in points); events are { load(), close(completed), error({ code, message }), resize(width, height) }. Returns { load(done), show(done), hide(), destroy() }.
     */
    ad(kind, unitId, style, events) {
      const o = { adUnitId: unitId }
      if (kind === 'banner') o.style = Object.assign({}, style)
      const ad = api[AD_MAKERS[kind]](o)
      if (!ad) throw new Error(AD_MAKERS[kind] + ' made no ad')
      const promised = (p, done) => {
        done = once(done)
        Promise.resolve(p).then(
          () => done(null),
          (e) => done(failure(e)),
        )
      }
      if (kind === 'banner') return bannerAd(ad, events, promised)
      // WeChat's and Douyin's mini games hand every create the same rewarded ad (WeChat's mini programs one per page), so several Go ads may hold one host object: it is shared by object, and each Go ad on it is an owner.
      const s = sharedAd(ad, kind)
      const owner = { events }
      s.owners.add(owner)
      return {
        load(done) {
          s.asker = owner
          try {
            promised(ad.load(), done)
          } catch (e) {
            done(failure(e))
          }
        },
        show(done) {
          s.asker = owner
          s.shower = owner
          done = once(done)
          const fail = (e) => done(failure(e))
          let p
          try {
            p = ad.show()
          } catch (e) {
            return fail(e)
          }
          // show rejects when no ad is loaded, as after a failed load or a close: load one and show it once more, as the platforms' guides do.
          Promise.resolve(p).then(
            () => done(null),
            () =>
              Promise.resolve()
                .then(() => ad.load())
                .then(() => ad.show())
                .then(() => done(null), fail),
          )
        },
        hide() {},
        destroy() {
          if (!s.owners.delete(owner)) return
          if (s.asker === owner) s.asker = null
          if (s.shower === owner) s.shower = null
          if (s.owners.size > 0) return
          sharedAds.delete(ad)
          if (typeof ad.offLoad === 'function') ad.offLoad(s.onLoad)
          if (typeof ad.offError === 'function') ad.offError(s.onError)
          if (typeof ad.offClose === 'function') ad.offClose(s.onClose)
          if (typeof ad.destroy === 'function') ad.destroy()
        },
      }
    },
    /** Asks for a virtual payment with the platform's own params: WeChat's mini games requestMidasPayment, or requestMidasPaymentGameItem for an item; its mini programs requestVirtualPayment; Douyin's requestGamePayment. A cancellation answers cancelled. */
    pay(item, params, done) {
      let name
      if (platform === 'douyin') name = 'requestGamePayment'
      else if (!game) name = 'requestVirtualPayment'
      else name = item ? 'requestMidasPaymentGameItem' : 'requestMidasPayment'
      if (typeof api[name] !== 'function') return done({ code: 0, message: name + ' is not available', unsupported: true })
      // WeChat's requestMidasPayment documents 1 (用户取消支付) and 7 (支付取消) as cancellations besides -2.
      let codes = [-2]
      if (name === 'requestMidasPayment') codes = [-2, 1, 7]
      else if (name === 'requestMidasPaymentGameItem') codes = [-2, 1]
      request((x) => api[name](x), params, (e) => done(e && Object.assign(e, { cancelled: cancelled(e, codes) })))
    },
    /** Asks the user to subscribe to templateIds; answers [[id, status], ...] for each asked. */
    subscribe(templateIds, done) {
      request((x) => api.requestSubscribeMessage(x), { tmplIds: templateIds.slice() }, done, (r) =>
        templateIds.filter((id) => typeof r[id] === 'string').map((id) => [id, r[id]]),
      )
    },
    /** Makes the game club button: o is { icon, left, top, width, height, openlink } in points; tap() runs on each tap. Returns { show(), hide(), destroy() }. */
    gameClub(o, tap) {
      const opts = { type: 'image', icon: o.icon || 'green', style: { left: o.left, top: o.top, width: o.width, height: o.height } }
      if (o.openlink) opts.openlink = o.openlink
      const button = api.createGameClubButton(opts)
      if (!button) throw new Error('createGameClubButton made no button')
      const onTap = () => tap()
      if (typeof button.onTap === 'function') button.onTap(onTap)
      return {
        show: () => button.show(),
        hide: () => button.hide(),
        destroy() {
          if (typeof button.offTap === 'function') button.offTap(onTap)
          button.destroy()
        },
      }
    },
  }
  return host
}

module.exports = { API, DOCUMENTED, apisOf, pageShares, menuOffByDefault, launchOf, shareOf, failure, createHost }
