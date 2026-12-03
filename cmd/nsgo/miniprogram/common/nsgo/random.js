// The runtime's crypto.getRandomValues: ChaCha20 (RFC 8439) keyed by a seed from the host's secure source, with fast key erasure. Go's crypto/rand reads getRandomValues synchronously, while mini programs and mini games only have an asynchronous secure source (wx.getRandomValues and its likes), so the runtime seeds a generator before Go starts, serves every read from it and reseeds it in the background. A host without a secure source (Alipay, Douyin's sandbox, a Douyin base library before 2.87.0) still starts: the generator is seeded from the weak entropy the host has (the time, performance.now and Math.random mixed), and the bridge's secureRandom, which Go reports as core.Env.HasSecureRandom, is false.

'use strict'

// The bytes of a seed, a ChaCha20 key.
const SEED_BYTES = 32
// How often the generator takes a fresh seed while the app runs, in milliseconds.
const RESEED_MS = 60000
// The most one call fills, as the web's getRandomValues.
const MAX_BYTES = 65536

function rotl(v, n) {
  return (v << n) | (v >>> (32 - n))
}

function quarter(x, a, b, c, d) {
  x[a] += x[b]
  x[d] = rotl(x[d] ^ x[a], 16)
  x[c] += x[d]
  x[b] = rotl(x[b] ^ x[c], 12)
  x[a] += x[b]
  x[d] = rotl(x[d] ^ x[a], 8)
  x[c] += x[d]
  x[b] = rotl(x[b] ^ x[c], 7)
}

/** Writes ChaCha20's block for key (8 words), counter and nonce (3 words) to out, 64 bytes (RFC 8439, 2.3). */
function chacha20Block(key, counter, nonce, out) {
  const s = new Uint32Array(16)
  s[0] = 0x61707865
  s[1] = 0x3320646e
  s[2] = 0x79622d32
  s[3] = 0x6b206574
  s.set(key, 4)
  s[12] = counter
  s.set(nonce, 13)
  const x = s.slice()
  for (let i = 0; i < 10; i++) {
    quarter(x, 0, 4, 8, 12)
    quarter(x, 1, 5, 9, 13)
    quarter(x, 2, 6, 10, 14)
    quarter(x, 3, 7, 11, 15)
    quarter(x, 0, 5, 10, 15)
    quarter(x, 1, 6, 11, 12)
    quarter(x, 2, 7, 8, 13)
    quarter(x, 3, 4, 9, 14)
  }
  for (let i = 0; i < 16; i++) {
    const v = (x[i] + s[i]) >>> 0
    out[4 * i] = v & 0xff
    out[4 * i + 1] = (v >>> 8) & 0xff
    out[4 * i + 2] = (v >>> 16) & 0xff
    out[4 * i + 3] = v >>> 24
  }
  x.fill(0)
  s.fill(0)
}

/** The little-endian words of bytes. */
function words(bytes, n) {
  const w = new Uint32Array(n)
  for (let i = 0; i < n; i++) {
    w[i] = bytes[4 * i] | (bytes[4 * i + 1] << 8) | (bytes[4 * i + 2] << 16) | (bytes[4 * i + 3] << 24)
  }
  return w
}

/**
 * A generator with the web's crypto.getRandomValues, which throws until seed has given it a key. Each call draws its bytes from ChaCha20 under the current key (zero nonce, counter from 1) and replaces the key with block 0's first 32 bytes, so no two calls share a key and the bytes already given cannot be recomputed from a later state. A seed is XORed into the key, so a reseed never weakens it.
 */
function createGenerator() {
  const key = new Uint32Array(8)
  const nonce = new Uint32Array(3)
  const block = new Uint8Array(64)
  let seeded = false
  return {
    seeded: () => seeded,
    seed(bytes) {
      if (!bytes || bytes.length < SEED_BYTES) throw new Error('nsgo: a random seed needs ' + SEED_BYTES + ' bytes')
      const w = words(bytes, 8)
      for (let i = 0; i < 8; i++) key[i] ^= w[i]
      w.fill(0)
      seeded = true
    },
    getRandomValues(a) {
      // Go hands it views of the module's memory, whose buffer the host's WebAssembly made, so the buffer is not checked against this realm's ArrayBuffer.
      if (!a || !a.buffer || typeof a.byteLength !== 'number') {
        throw new TypeError('getRandomValues: not a typed array')
      }
      if (a.byteLength > MAX_BYTES) throw new Error('getRandomValues: more than ' + MAX_BYTES + ' bytes (QuotaExceededError)')
      if (!seeded) throw new Error('nsgo: getRandomValues before the runtime has a seed')
      const out = new Uint8Array(a.buffer, a.byteOffset, a.byteLength)
      chacha20Block(key, 0, nonce, block)
      const next = words(block, 8)
      for (let at = 0, counter = 1; at < out.length; counter++) {
        chacha20Block(key, counter, nonce, block)
        const n = Math.min(64, out.length - at)
        out.set(n === 64 ? block : block.subarray(0, n), at)
        at += n
      }
      key.set(next)
      next.fill(0)
      block.fill(0)
      return a
    },
  }
}

/**
 * The host's secure random source: a function of a length that resolves to that many bytes, or null when the host has none. It is the platform's asynchronous getRandomValues ({ length, success({ randomValues }), fail }: WeChat's wx.getRandomValues and Douyin's tt.getRandomValues), else UserCryptoManager.getRandomValues (WeChat's, the one mini games have), else crypto, a standard crypto.getRandomValues the host's global may hold.
 */
function hostSource(api, crypto) {
  let call = null
  if (api && typeof api.getRandomValues === 'function') call = (o) => api.getRandomValues(o)
  else if (api && typeof api.getUserCryptoManager === 'function') {
    const manager = api.getUserCryptoManager()
    if (manager && typeof manager.getRandomValues === 'function') call = (o) => manager.getRandomValues(o)
  }
  if (call) {
    return (length) =>
      new Promise((resolve, reject) =>
        call({
          length,
          success(r) {
            const b = r && r.randomValues
            if (b && b.byteLength === length) resolve(new Uint8Array(b))
            else reject(new Error('nsgo: getRandomValues gave no ' + length + ' bytes'))
          },
          fail: (e) => reject(new Error('nsgo: getRandomValues failed: ' + ((e && e.errMsg) || e))),
        }),
      )
  }
  if (crypto && typeof crypto.getRandomValues === 'function') {
    return (length) => Promise.resolve().then(() => crypto.getRandomValues(new Uint8Array(length)))
  }
  return null
}

// How many times weakEntropy ran, so two calls in the same millisecond differ.
let weakCalls = 0

/**
 * length bytes of weak entropy, for a host without a secure source: Math.random's bytes XORed with the wall clock, performance.now's microseconds where the global has it, and a count of calls. Anyone who can guess when the app started can narrow these down, so the generator they seed is not secure; they only keep different starts from sharing a stream.
 */
function weakEntropy(length) {
  const out = new Uint8Array(length)
  for (let i = 0; i < length; i++) out[i] = Math.floor(Math.random() * 256)
  /* global performance */
  const perf = typeof performance !== 'undefined' && performance && typeof performance.now === 'function' ? performance.now() : 0
  const mix = [Date.now(), Math.floor(perf * 1000), ++weakCalls]
  for (let j = 0; j < mix.length && 8 * j + 8 <= length; j++) {
    const v = mix[j]
    const lo = v >>> 0
    const hi = Math.floor(v / 4294967296) >>> 0
    for (let k = 0; k < 4; k++) {
      out[8 * j + k] ^= (lo >>> (8 * k)) & 0xff
      out[8 * j + 4 + k] ^= (hi >>> (8 * k)) & 0xff
    }
  }
  return out
}

/**
 * Seeds generator, then again every RESEED_MS with timers' setTimeout and clearTimeout, and resolves to { secure, stop }: stop ends the reseeding, and secure says the seed came from source. Without a source, or when its first seed fails, the generator is seeded from weak (weakEntropy unless given) and secure is false: the app still starts, and core.Env.HasSecureRandom tells it. A secure generator reseeds from source, a failed reseed keeping the current key, which stays secure, and trying again at the next interval; a weak one mixes in fresh weak entropy.
 */
function seed(generator, source, timers, weak = weakEntropy) {
  const first = source
    ? source(SEED_BYTES).then(
        (bytes) => ({ bytes, secure: true }),
        (e) => {
          console.warn('nsgo: the secure random source failed, so crypto/rand is seeded from weak entropy', e)
          return { bytes: weak(SEED_BYTES), secure: false }
        },
      )
    : Promise.resolve().then(() => {
        console.warn('nsgo: this host has no secure random source (getRandomValues), so crypto/rand is seeded from weak entropy')
        return { bytes: weak(SEED_BYTES), secure: false }
      })
  return first.then(({ bytes, secure }) => {
    const next = secure ? () => source(SEED_BYTES) : () => Promise.resolve().then(() => weak(SEED_BYTES))
    let timer = null
    let stopped = false
    const again = () => {
      timer = timers.setTimeout(() => {
        timer = null
        if (stopped) return
        next()
          .then((b) => {
            if (!stopped) generator.seed(b)
          })
          .catch((e) => console.warn('nsgo: reseeding the random generator failed', e))
          .then(() => {
            if (!stopped) again()
          })
      }, RESEED_MS)
    }
    generator.seed(bytes)
    again()
    return {
      secure,
      stop() {
        stopped = true
        if (timer != null) timers.clearTimeout(timer)
        timer = null
      },
    }
  })
}

module.exports = { createGenerator, hostSource, seed, weakEntropy, chacha20Block, SEED_BYTES, RESEED_MS }
