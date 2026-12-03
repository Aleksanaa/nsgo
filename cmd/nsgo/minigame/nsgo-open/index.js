// NSGo's friend ranking in a mini game's open data context, the directory game.json's openDataContext names when nsgo.yaml sets minigame.friend_ranking: it runs apart from the game, the only place the host hands out friends' hosted data, and draws their scores on the shared canvas, which the game's screen painter shows as the picture of an image whose source is miniprogram.RankingImage.
//
// The game asks for a ranking with a message ({ nsgo: 'ranking', key, ticket, width, height, ratio, dark }, package miniprogram's ShowRanking); the context fetches the friends' data under key (a group's for a WeChat share ticket) and draws one row per friend, the highest score first: the rank, the avatar, the nickname and the score. A value is ranked by its wxgame.score or ttgame.score, the fields the platforms rank by, else by the number it holds.

'use strict'

/* global wx, tt */
const host = typeof wx !== 'undefined' ? wx : tt

const canvas = host.getSharedCanvas()
const ctx = canvas.getContext('2d')
// Avatars by URL, drawn once loaded.
const avatars = {}
let shown = null

/** The score a hosted value holds, or null. */
function scoreOf(value) {
  let v = value
  try {
    v = JSON.parse(value)
  } catch (e) {
    return null
  }
  if (v && typeof v === 'object') {
    const game = v.wxgame || v.ttgame
    v = game ? game.score : v.score
  }
  return typeof v === 'number' && isFinite(v) ? v : null
}

/** The rows of the friends' data under key, the highest score first. */
function rowsOf(data, key) {
  const rows = []
  for (const user of data || []) {
    const kv = (user.KVDataList || []).find((x) => x.key === key)
    const score = kv ? scoreOf(kv.value) : null
    if (score == null) continue
    rows.push({ name: user.nickname || '', avatar: user.avatarUrl || '', score })
  }
  rows.sort((a, b) => b.score - a.score)
  return rows
}

/** The avatar at url, loading it the first time. */
function avatar(url) {
  if (!url) return null
  let a = avatars[url]
  if (!a) {
    const img = host.createImage()
    a = avatars[url] = { img, loaded: false }
    img.onload = () => {
      a.loaded = true
      if (shown) draw(shown.message, shown.rows)
    }
    img.src = url
  }
  return a.loaded ? a.img : null
}

/** Draws rows on the shared canvas as message asked. */
function draw(message, rows) {
  shown = { message, rows }
  const r = message.ratio || 1
  const width = canvas.width
  const height = canvas.height
  const fg = message.dark ? '#ffffff' : '#111111'
  const muted = message.dark ? 'rgba(255,255,255,0.6)' : 'rgba(0,0,0,0.5)'
  ctx.clearRect(0, 0, width, height)
  const row = 56 * r
  const pad = 16 * r
  const size = 40 * r
  ctx.textBaseline = 'middle'
  rows.forEach((x, i) => {
    const y = i * row
    if (y > height) return
    const mid = y + row / 2
    ctx.fillStyle = i < 3 ? '#f5a623' : muted
    ctx.font = 'bold ' + 17 * r + 'px sans-serif'
    ctx.textAlign = 'center'
    ctx.fillText(String(i + 1), pad + 12 * r, mid)
    const img = avatar(x.avatar)
    const left = pad + 32 * r
    if (img) ctx.drawImage(img, left, mid - size / 2, size, size)
    else {
      ctx.fillStyle = muted
      ctx.fillRect(left, mid - size / 2, size, size)
    }
    ctx.textAlign = 'left'
    ctx.fillStyle = fg
    ctx.font = 15 * r + 'px sans-serif'
    ctx.fillText(x.name, left + size + 12 * r, mid, width - left - size - 100 * r)
    ctx.textAlign = 'right'
    ctx.font = 'bold ' + 17 * r + 'px sans-serif'
    ctx.fillText(String(x.score), width - pad, mid)
  })
}

/** Fetches the friends' data the message names and draws it. */
function rank(message) {
  const key = String(message.key || '')
  const done = (res) => draw(message, rowsOf((res && res.data) || [], key))
  const fail = (e) => console.warn('nsgo: the friend ranking did not load', e && e.errMsg)
  if (typeof host.getFriendCloudStorage === 'function') {
    if (message.ticket && typeof host.getGroupCloudStorage === 'function') {
      host.getGroupCloudStorage({ shareTicket: message.ticket, keyList: [key], success: done, fail })
    } else {
      host.getFriendCloudStorage({ keyList: [key], success: done, fail })
    }
  } else {
    host.getCloudStorageByRelation({ type: 'friend', keyList: [key], success: done, fail })
  }
}

host.onMessage((message) => {
  if (message && message.nsgo === 'ranking') rank(message)
})

if (typeof module !== 'undefined') module.exports = { scoreOf, rowsOf }
