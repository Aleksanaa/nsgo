package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
	"github.com/nsgo-dev/nsgo/core"
)

// hostTestVM runs host.js on moejs as hostjs (its exports), with check and a stand-in builder: stub(names) is an object with a function of each name that records its options in calls[name] and answers its success with answers[name] (or fail with failures[name]).
func hostTestVM(t *testing.T) *jsvm.Runtime {
	t.Helper()
	vm := runRandomModule(t)
	src, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/host.js")
	if err != nil {
		t.Fatal(err)
	}
	vm.Set("srcHost", string(src))
	runJS(t, vm, `var module = { exports: {} }
new Function('module', srcHost)(module)
var hostjs = module.exports
var calls = {}, answers = {}, failures = {}
function stub(names) {
  var api = {}
  names.forEach(function (n) {
    api[n] = function (o) {
      (calls[n] = calls[n] || []).push(o)
      if (o && failures[n]) o.fail(failures[n])
      else if (o && o.success) o.success(answers[n] || { errMsg: n + ':ok' })
    }
  })
  return api
}
var WX_GAME = ['getLaunchOptionsSync', 'onShow', 'offShow', 'shareAppMessage', 'onShareAppMessage', 'showShareMenu', 'getShareInfo', 'setUserCloudStorage', 'getOpenDataContext',
  'createRewardedVideoAd', 'createInterstitialAd', 'createBannerAd', 'requestMidasPayment', 'requestMidasPaymentGameItem', 'requestSubscribeMessage', 'createGameClubButton']
var TT_GAME = ['getLaunchOptionsSync', 'onShow', 'shareAppMessage', 'onShareAppMessage', 'showShareMenu', 'setUserCloudStorage', 'getOpenDataContext',
  'createRewardedVideoAd', 'createInterstitialAd', 'createBannerAd', 'requestGamePayment', 'requestSubscribeMessage']`)
	return vm
}

// TestMiniProgramHostAPIBits holds host.js's API bits to internal/driver's MiniProgramAPI, which Go reads them as.
func TestMiniProgramHostAPIBits(t *testing.T) {
	vm := hostTestVM(t)
	want := map[string]core.MiniProgramAPI{
		"launch": core.MiniProgramLaunch, "share": core.MiniProgramShare, "shareMenu": core.MiniProgramShareMenu, "shareTicket": core.MiniProgramShareTicket,
		"cloudStorage": core.MiniProgramCloudStorage, "ranking": core.MiniProgramRanking, "rewardedAd": core.MiniProgramRewardedAd,
		"interstitialAd": core.MiniProgramInterstitialAd, "bannerAd": core.MiniProgramBannerAd, "payment": core.MiniProgramPayment,
		"subscribe": core.MiniProgramSubscribe, "gameClub": core.MiniProgramGameClub,
	}
	if got := runJS(t, vm, `String(Object.keys(hostjs.API).length)`); got != fmt.Sprint(len(want)) {
		t.Fatalf("host.js has %s API bits, Go %d", got, len(want))
	}
	for name, bit := range want {
		if got := runJS(t, vm, `String(hostjs.API['`+name+`'])`); got != fmt.Sprint(uint32(bit)) {
			t.Errorf("host.js's %s is %s, Go's %d", name, got, bit)
		}
	}
}

func TestMiniProgramHostAPIsByPlatform(t *testing.T) {
	vm := hostTestVM(t)
	runJS(t, vm, `var A = hostjs.API
var all = 0
Object.keys(A).forEach(function (k) { all |= A[k] })
check(hostjs.apisOf('wechat', stub(WX_GAME), true, 'nsgo-open') === all, 'a WeChat mini game has every API')
check(hostjs.apisOf('wechat', stub(WX_GAME), true, '') === (all & ~A.ranking), 'the ranking needs the open data context')
var wxProgram = stub(WX_GAME.concat(['onAppShow', 'hideShareMenu', 'requestVirtualPayment']))
check(hostjs.apisOf('wechat', wxProgram, false, '') === (A.launch | A.shareMenu | A.shareTicket | A.rewardedAd | A.interstitialAd | A.payment | A.subscribe), 'a WeChat mini program ' + hostjs.apisOf('wechat', wxProgram, false, ''))
check(hostjs.apisOf('douyin', stub(TT_GAME), true, 'nsgo-open') === (all & ~A.shareTicket & ~A.gameClub), 'a Douyin mini game')
check(hostjs.apisOf('douyin', stub(['getLaunchOptionsSync', 'onAppShow', 'showShareMenu', 'hideShareMenu', 'createRewardedVideoAd']), false, '') === (A.launch | A.shareMenu), 'a Douyin mini program')
check(hostjs.apisOf('qq', stub(WX_GAME), true, 'x') === 0 && hostjs.apisOf('alipay', stub(WX_GAME), false, '') === 0, 'QQ and Alipay document none of them')
check(hostjs.apisOf('wechat', stub(['getLaunchOptionsSync']), true, '') === 0, 'a host without onShow has no launch options')
check(hostjs.apisOf('wechat', null, true, '') === 0, 'no host')`)
}

func TestMiniProgramHostLaunchAndShow(t *testing.T) {
	vm := hostTestVM(t)
	runJS(t, vm, `var wx = stub(['onShow', 'offShow', 'onAppShow', 'offAppShow'])
wx.getLaunchOptionsSync = function () { return { scene: 1007, query: { level: '3', n: 4 }, shareTicket: 'T', referrerInfo: { appId: 'wxa', extraData: { a: 1 } } } }
var l = hostjs.createHost('wechat', wx, { game: true }).launch()
check(l.scene === '1007' && JSON.stringify(l.query) === '[["level","3"],["n","4"]]' && l.shareTicket === 'T' && l.referrerAppId === 'wxa' && l.referrerData === '{"a":1}' && l.path === '', 'WeChat launch ' + JSON.stringify(l))
var tt = { getLaunchOptionsSync: function () { return { scene: '011004', query: {}, refererInfo: { appId: 'tta' } } } }
l = hostjs.createHost('douyin', tt, { game: true }).launch()
check(l.scene === '011004' && l.referrerAppId === 'tta' && l.referrerData === '' && l.query.length === 0, 'Douyin spells refererInfo ' + JSON.stringify(l))
check(hostjs.launchOf(null).scene === '' && hostjs.launchOf(undefined).query.length === 0, 'no options')
var shown = []
var off = hostjs.createHost('wechat', wx, { game: true }).onShow(function (o) { shown.push(o.query) })
calls.onShow[0]({ scene: 1007, query: { level: '5' } })
off()
check(JSON.stringify(shown) === '[[["level","5"]]]' && calls.offShow[0] === calls.onShow[0], 'a game listens with onShow and stops with offShow')
hostjs.createHost('wechat', wx, {}).onShow(function () {})
check(calls.onAppShow.length === 1, 'a mini program listens with onAppShow')
var old = { onShow: function (f) { old.listener = f } }
var after = 0
hostjs.createHost('wechat', old, { game: true }).onShow(function () { after++ })()
old.listener({ scene: 1001 })
check(after === 0, 'a host without offShow keeps the listener, which stops calling once stopped')`)
}

func TestMiniProgramHostShare(t *testing.T) {
	vm := hostTestVM(t)
	runJS(t, vm, `var wx = stub(WX_GAME)
var h = hostjs.createHost('wechat', wx, { game: true })
var answered = 'none'
h.share({ title: 'Level 3', imageUrl: 'resources/card.png', templateId: 'img1', query: 'level=3' }, function (e) { answered = e })
check(answered === null, 'WeChat answers as it asks')
check(JSON.stringify(calls.shareAppMessage[0]) === '{"title":"Level 3","imageUrl":"resources/card.png","query":"level=3","imageUrlId":"img1"}', 'WeChat card ' + JSON.stringify(calls.shareAppMessage[0]))
h.setShareCard({ title: 'A', query: 'x=1' })
h.setShareCard({ title: 'B', query: 'x=2' })
check(calls.onShareAppMessage.length === 1, 'the menu listener is added once')
check(JSON.stringify(calls.onShareAppMessage[0]()) === '{"title":"B","query":"x=2"}', 'the menu shares the latest card')
h.setShareCard(null)
check(JSON.stringify(calls.onShareAppMessage[0]()) === '{}', 'no card shares the platform default')
h.showShareMenu(true, function () {})
check(calls.showShareMenu[1].withShareTicket === true, 'withShareTicket')
var tt = stub(TT_GAME)
failures.shareAppMessage = { errMsg: 'shareAppMessage:fail cancel', errNo: 10502 }
var tth = hostjs.createHost('douyin', tt, { game: true })
tth.share({ title: 'T', imageUrl: 'x.png', templateId: 'tpl', query: 'a=b' }, function (e) { answered = e })
check(answered && answered.cancelled && answered.code === 10502, 'Douyin reports a cancellation ' + JSON.stringify(answered))
check(JSON.stringify(calls.shareAppMessage[1]).indexOf('"templateId":"tpl"') > 0 && !('imageUrl' in calls.shareAppMessage[1]), 'Douyin takes templateId and no picture')
tth.showShareMenu(true, function () {})
check(!('withShareTicket' in calls.showShareMenu[2]), 'Douyin has no share ticket')
var mp = hostjs.createHost('wechat', stub(['showShareMenu', 'hideShareMenu']), {})
mp.setShareCard({ title: 'P', imageUrl: 'p.png', query: 'level=3' })
check(JSON.stringify(mp.shareMessage()) === '{"title":"P","imageUrl":"p.png","path":"/pages/index/index?level=3"}', 'a mini program shares its page ' + JSON.stringify(mp.shareMessage()))`)
}

// TestMiniProgramHostShareMenuOptIn holds the share item to the app's asking: hidden at a WeChat page's load though the page defines onShareAppMessage, shown by OnShareRequest's first card or ShowShareMenu, hidden again when the card goes unless ShowShareMenu asked; Douyin's pages are hidden only below base library 2.91.0, where defining the method shows the item, and QQ's and Alipay's pages leave the method out.
func TestMiniProgramHostShareMenuOptIn(t *testing.T) {
	vm := hostTestVM(t)
	runJS(t, vm, `var names = ['getLaunchOptionsSync', 'onAppShow', 'showShareMenu', 'hideShareMenu']
check(hostjs.pageShares('wechat') && hostjs.pageShares('douyin') && !hostjs.pageShares('qq') && !hostjs.pageShares('alipay'), 'the page defines onShareAppMessage on WeChat and Douyin only')
var wx = stub(names)
var mp = hostjs.createHost('wechat', wx, {})
check(calls.hideShareMenu.length === 1 && !calls.showShareMenu, 'a WeChat page hides the item at load')
mp.setShareCard({ title: 'A' })
mp.setShareCard({ title: 'B' })
check(calls.showShareMenu.length === 1 && calls.showShareMenu[0].withShareTicket === false, 'the first card shows it, once')
mp.setShareCard(null)
check(calls.hideShareMenu.length === 2, 'the card going hides it again')
mp.showShareMenu(true, function () {})
mp.setShareCard({ title: 'C' })
mp.setShareCard(null)
check(calls.showShareMenu.length === 2 && calls.showShareMenu[1].withShareTicket === true && calls.hideShareMenu.length === 2, 'after ShowShareMenu a card neither shows nor hides it')
calls = {}
var g = hostjs.createHost('wechat', stub(WX_GAME.concat(['hideShareMenu'])), { game: true })
check(!calls.hideShareMenu && !calls.showShareMenu, 'a WeChat mini game keeps the item disabled as the platform does, without calls')
g.setShareCard({ title: 'G' })
check(calls.showShareMenu.length === 1 && calls.onShareAppMessage.length === 1, 'a mini game card registers the listener and shows the item')
calls = {}
var tt = stub(names)
tt.getSystemInfoSync = function () { return { SDKVersion: '2.90.9' } }
hostjs.createHost('douyin', tt, {})
check(JSON.stringify(calls.hideShareMenu) === '[{"menus":["share"]}]', 'Douyin below 2.91.0 hides the share item only ' + JSON.stringify(calls.hideShareMenu))
calls = {}
tt.getSystemInfoSync = function () { return { SDKVersion: '3.10.0' } }
var dp = hostjs.createHost('douyin', tt, {})
check(!calls.hideShareMenu, 'Douyin from 2.91.0 shows it on every page anyway')
dp.setShareCard({ title: 'D' })
dp.setShareCard(null)
check(calls.showShareMenu.length === 1 && !calls.hideShareMenu, 'nor hides it when the card goes')
check(dp.shareMessage() === undefined, 'a Douyin 2.91.0 page without a card answers nothing, leaving the platform its card')
dp.setShareCard({ title: 'E', query: 'q=1' })
check(JSON.stringify(dp.shareMessage()) === '{"title":"E","path":"/pages/index/index?q=1"}', 'and the app card once set ' + JSON.stringify(dp.shareMessage()))
dp.setShareCard(null)
check(dp.shareMessage() === undefined, 'and nothing again once the card goes')
check(JSON.stringify(hostjs.createHost('wechat', stub(names), {}).shareMessage()) === '{"path":"/pages/index/index"}', 'a WeChat page without a card answers itself')
calls = {}
hostjs.createHost('qq', stub(names), {})
hostjs.createHost('alipay', stub(names), {})
check(!calls.hideShareMenu && !calls.showShareMenu, 'QQ and Alipay are left alone')`)
}

func TestMiniProgramHostDataAndRanking(t *testing.T) {
	vm := hostTestVM(t)
	runJS(t, vm, `var wx = stub(WX_GAME)
var posted = [], canvas = { width: 1, height: 1 }
wx.getOpenDataContext = function () { return { canvas: canvas, postMessage: function (m) { posted.push(m) } } }
answers.getShareInfo = { encryptedData: 'E', iv: 'I' }
var h = hostjs.createHost('wechat', wx, { game: true, openData: 'nsgo-open' })
var info
h.shareInfo('T', function (e, r) { info = r })
check(calls.getShareInfo[0].shareTicket === 'T' && info.encryptedData === 'E' && info.iv === 'I' && info.cloudID === '', 'share info')
var saved = 'none'
h.setCloudStorage([['score', '{"wxgame":{"score":9}}']], function (e) { saved = e })
check(saved === null && JSON.stringify(calls.setUserCloudStorage[0].KVDataList) === '[{"key":"score","value":"{\\"wxgame\\":{\\"score\\":9}}"}]', 'KVDataList')
failures.setUserCloudStorage = { errMsg: 'setUserCloudStorage:fail', errCode: -1 }
h.setCloudStorage([['a', 'b']], function (e) { saved = e })
check(saved.code === -1 && saved.message === 'setUserCloudStorage:fail', 'a failure ' + JSON.stringify(saved))
check(h.ranking({ key: 'score', width: 600, height: 800, ratio: 2, dark: true }) === true, 'ranking')
check(canvas.width === 600 && canvas.height === 800, 'the game sizes the shared canvas')
check(JSON.stringify(posted[0]) === '{"nsgo":"ranking","key":"score","ticket":"","width":600,"height":800,"ratio":2,"dark":true}', 'message ' + JSON.stringify(posted[0]))
check(h.sharedCanvas() === canvas, 'shared canvas')
var none = hostjs.createHost('wechat', wx, { game: true })
check(none.ranking({ key: 'k' }) === false && none.sharedCanvas() === null, 'no open data context without nsgo.yaml declaring it')`)
}

func TestMiniProgramHostAds(t *testing.T) {
	vm := hostTestVM(t)
	runJS(t, vm, `function makeAd(log) {
  var on = {}
  var ad = { load: function () { log.push('load'); return ad.loadResult }, show: function () { log.push('show'); return Promise.resolve() }, destroy: function () { log.push('destroy') }, hide: function () { log.push('hide') } }
  ;['Load', 'Error', 'Close', 'Resize'].forEach(function (n) {
    ad['on' + n] = function (f) { (on[n] = on[n] || []).push(f) }
    ad['off' + n] = function (f) { on[n] = (on[n] || []).filter(function (g) { return g !== f }) }
  })
  ad.fire = function (n, x) { (on[n] || []).slice().forEach(function (f) { f(x) }) }
  ad.on = on
  ad.loadResult = Promise.resolve()
  return ad
}
var log = [], made = {}, events = []
var wx = {
  createRewardedVideoAd: function (o) { made.rewarded = o; return made.r = makeAd(log) },
  createBannerAd: function (o) { made.banner = o; return made.b = makeAd(log) },
}
var h = hostjs.createHost('wechat', wx, { game: true })
var ev = { load: function () { events.push('load') }, close: function (c) { events.push('close:' + c) }, error: function (e) { events.push('error:' + e.code) }, resize: function (w, hh) { events.push('resize:' + w + 'x' + hh) } }
var ad = h.ad('rewarded', 'unit-r', null, ev)
check(made.rewarded.adUnitId === 'unit-r' && !('style' in made.rewarded), 'rewarded options')
var loaded = 'none', shown = 'none'
ad.load(function (e) { loaded = e })
ad.show(function (e) { shown = e })
made.r.fire('Close', { isEnded: true }); made.r.fire('Close', { isEnded: false }); made.r.fire('Close', undefined)
made.r.fire('Error', { errMsg: 'no fill', errCode: 1004 })
check(events.join() === 'close:true,close:false,close:true,error:1004', 'events ' + events.join())
ad.destroy()
check(made.r.on.Close.length === 0 && made.r.on.Error.length === 0 && log.indexOf('destroy') >= 0, 'destroy stops listening')
var failed = 'none'
var bad = h.ad('rewarded', 'unit-x', null, ev)
made.r.loadResult = Promise.reject({ errMsg: 'invalid unit', errCode: 1002 })
bad.load(function (e) { failed = e })`)
	runJS(t, vm, `check(loaded === null && shown === null, 'load and show answer ' + loaded + ' ' + shown)
check(failed && failed.code === 1002, 'a rejected load ' + JSON.stringify(failed))
var banner = h.ad('banner', 'unit-b', { left: 10, top: 20, width: 300 }, ev)
check(JSON.stringify(made.banner.style) === '{"left":10,"top":20,"width":300}', 'banner style')
var bl = 'none'
banner.load(function (e) { bl = e })
check(bl === 'none', 'a banner waits for its load')
made.b.fire('Load'); made.b.fire('Resize', { width: 300, height: 104 })
check(bl === null, 'a banner answers its load')
var again = 'none'
banner.load(function (e) { again = e })
check(again === null, 'a loaded banner answers at once')
banner.hide()
check(log.indexOf('hide') >= 0 && events.indexOf('resize:300x104') >= 0, 'hide and resize')
var thrown = null
try { h.ad('interstitial', 'u', null, ev) } catch (e) { thrown = e }
check(thrown, 'a host without the maker throws for Go to report')`)
}

// TestMiniProgramHostSharesARewardedAd checks that Go ads on one host object, as WeChat's and Douyin's mini games hand every create the same rewarded ad, each get only their own close and error, and that the object is destroyed with the last of them.
func TestMiniProgramHostSharesARewardedAd(t *testing.T) {
	vm := hostTestVM(t)
	runJS(t, vm, `var on = {}, log = []
var single = { load: function () { log.push('load'); return Promise.resolve() }, show: function () { log.push('show'); return Promise.resolve() }, destroy: function () { log.push('destroy') } }
;['Load', 'Error', 'Close'].forEach(function (n) {
  single['on' + n] = function (f) { (on[n] = on[n] || []).push(f) }
  single['off' + n] = function (f) { on[n] = (on[n] || []).filter(function (g) { return g !== f }) }
})
function fire(n, x) { (on[n] || []).slice().forEach(function (f) { f(x) }) }
var h = hostjs.createHost('wechat', { createRewardedVideoAd: function () { return single } }, { game: true })
var events = []
function ev(name) { return { load: function () {}, close: function (c) { events.push(name + ':close:' + c) }, error: function (e) { events.push(name + ':error:' + e.code) }, resize: function () {} } }
var shop = h.ad('rewarded', 'u', null, ev('shop')), level = h.ad('rewarded', 'u', null, ev('level'))
check(on.Close.length === 1 && on.Error.length === 1, 'the shared ad is listened to once')
fire('Error', { errCode: 1000 })
level.show(function () {})
fire('Close', { isEnded: true })
shop.load(function () {})
fire('Error', { errCode: 1004 })
check(events.join() === 'shop:error:1000,level:error:1000,level:close:true,shop:error:1004', 'events ' + events.join())
shop.destroy()
check(log.indexOf('destroy') < 0 && on.Close.length === 1, 'the other Go ad keeps the host ad')
events = []
fire('Close', { isEnded: false })
check(events.join() === 'level:close:false', 'the remaining ad still closes ' + events.join())
level.destroy()
level.destroy()
check(log.filter(function (x) { return x === 'destroy' }).length === 1 && on.Close.length === 0 && on.Error.length === 0 && on.Load.length === 0, 'the last Go ad destroys it')
var again = h.ad('rewarded', 'u', null, ev('again'))
check(on.Close.length === 1, 'a destroyed shared ad is listened to anew')
var tries = 0, shown = 'none'
single.show = function () { tries++; return tries === 1 ? Promise.reject({ errMsg: 'no ad', errCode: 1004 }) : Promise.resolve() }
log = []
again.show(function (e) { shown = e })
var failed = 'none'
var never = { load: function () { return Promise.reject({ errMsg: 'no fill', errCode: 1004 }) }, show: function () { return Promise.reject({ errMsg: 'not loaded', errCode: 1 }) }, onLoad: function () {}, onError: function () {}, onClose: function () {} }
hostjs.createHost('wechat', { createInterstitialAd: function () { return never } }, { game: true }).ad('interstitial', 'i', null, ev('i')).show(function (e) { failed = e })`)
	runJS(t, vm, `check(shown === null && tries === 2 && log.join() === 'load', 'a show with nothing loaded loads and shows once more ' + shown + ' ' + tries + ' ' + log.join())
check(failed && failed.code === 1004, 'a load that fails answers its error ' + JSON.stringify(failed))`)
}

func TestMiniProgramHostPaymentSubscribeAndClub(t *testing.T) {
	vm := hostTestVM(t)
	runJS(t, vm, `var answered = []
function pay(platform, game, item, names) {
  var api = stub(names)
  hostjs.createHost(platform, api, { game: game }).pay(item, { offerId: 'o', buyQuantity: 10 }, function (e) { answered.push(e) })
}
pay('wechat', true, false, ['requestMidasPayment'])
pay('wechat', true, true, ['requestMidasPaymentGameItem'])
pay('wechat', false, false, ['requestVirtualPayment'])
pay('douyin', true, false, ['requestGamePayment'])
check(calls.requestMidasPayment[0].offerId === 'o' && calls.requestMidasPaymentGameItem && calls.requestVirtualPayment && calls.requestGamePayment[0].buyQuantity === 10, 'each platform pays with its own API')
check(answered.join() === ',,,', 'paid ' + JSON.stringify(answered))
failures.requestMidasPayment = { errMsg: 'requestMidasPayment:fail cancel', errCode: 1 }
failures.requestGamePayment = { errMsg: 'requestGamePayment:fail 支付取消', errCode: -2 }
failures.requestVirtualPayment = { errMsg: 'requestVirtualPayment:fail', errCode: -15001 }
answered = []
pay('wechat', true, false, ['requestMidasPayment'])
pay('douyin', true, false, ['requestGamePayment'])
pay('wechat', false, false, ['requestVirtualPayment'])
pay('wechat', true, true, [])
check(answered[0].cancelled && answered[1].cancelled && !answered[2].cancelled && answered[2].code === -15001 && answered[3].unsupported, 'failures ' + JSON.stringify(answered))
failures.requestMidasPayment = { errMsg: 'requestMidasPayment:fail 支付取消', errCode: 7 }
answered = []
pay('wechat', true, false, ['requestMidasPayment'])
check(answered[0].cancelled, 'WeChat Midas reports 7 as a cancellation ' + JSON.stringify(answered))
answers.requestSubscribeMessage = { errMsg: 'requestSubscribeMessage:ok', t1: 'accept', t2: 'reject', other: 'x' }
var subs
hostjs.createHost('wechat', stub(['requestSubscribeMessage']), {}).subscribe(['t1', 't2', 't3'], function (e, r) { subs = r })
check(JSON.stringify(calls.requestSubscribeMessage[0].tmplIds) === '["t1","t2","t3"]' && JSON.stringify(subs) === '[["t1","accept"],["t2","reject"]]', 'subscribe ' + JSON.stringify(subs))
var club = { on: null, shown: 0, destroyed: 0 }
var wx = { createGameClubButton: function (o) { club.o = o; return { onTap: function (f) { club.on = f }, offTap: function () { club.on = null }, show: function () { club.shown++ }, hide: function () {}, destroy: function () { club.destroyed++ } } } }
var taps = 0
var b = hostjs.createHost('wechat', wx, { game: true }).gameClub({ icon: 'white', left: 1, top: 2, width: 40, height: 40, openlink: '' }, function () { taps++ })
club.on(); b.show(); b.destroy()
check(club.o.type === 'image' && club.o.icon === 'white' && club.o.style.width === 40 && !('openlink' in club.o) && taps === 1 && club.shown === 1 && club.destroyed === 1 && club.on === null, 'game club ' + JSON.stringify(club.o))`)
}

// TestMiniGameRankingRenderer runs the open data context's ranking on stand-ins of each platform's friend data and the shared canvas.
func TestMiniGameRankingRenderer(t *testing.T) {
	vm := runRandomModule(t)
	src, err := minigameRuntime.ReadFile("minigame/" + miniGameOpenData + "/index.js")
	if err != nil {
		t.Fatal(err)
	}
	vm.Set("srcRanking", string(src))
	runJS(t, vm, `function context(platform, data) {
  var drawn = [], listener = null, asked = []
  var ctx = {}
  ;['clearRect', 'fillRect', 'drawImage'].forEach(function (n) { ctx[n] = function () { drawn.push(n) } })
  ctx.fillText = function (text) { drawn.push('text:' + text) }
  var host = {
    getSharedCanvas: function () { return { width: 600, height: 800, getContext: function () { return ctx } } },
    onMessage: function (f) { listener = f },
    createImage: function () { return {} },
  }
  var answer = function (name) { return function (o) { asked.push(name + ':' + (o.shareTicket || o.type || '') + ':' + o.keyList.join()); o.success({ data: data }) } }
  if (platform === 'wechat') { host.getFriendCloudStorage = answer('friends'); host.getGroupCloudStorage = answer('group') } else host.getCloudStorageByRelation = answer('relation')
  var module = { exports: {} }
  new Function('module', platform === 'wechat' ? 'wx' : 'tt', srcRanking)(module, host)
  return { send: function (m) { listener(m) }, drawn: drawn, asked: asked, exports: module.exports }
}
var data = [
  { nickname: 'Low', avatarUrl: '', KVDataList: [{ key: 'score', value: '{"wxgame":{"score":3,"update_time":1}}' }] },
  { nickname: 'High', avatarUrl: 'https://a/b.png', KVDataList: [{ key: 'score', value: '{"wxgame":{"score":42,"update_time":1}}' }] },
  { nickname: 'Other', KVDataList: [{ key: 'coins', value: '7' }] },
  { nickname: 'Plain', KVDataList: [{ key: 'score', value: '10' }] },
]
var w = context('wechat', data)
check(JSON.stringify(w.exports.rowsOf(data, 'score').map(function (r) { return r.name + '=' + r.score })) === '["High=42","Plain=10","Low=3"]', 'ranked rows')
check(w.exports.scoreOf('{"ttgame":{"score":5}}') === 5 && w.exports.scoreOf('nope') === null && w.exports.scoreOf('{"x":1}') === null, 'scores')
w.send({ nsgo: 'other' })
check(w.asked.length === 0, 'another message is ignored')
w.send({ nsgo: 'ranking', key: 'score', ticket: '', ratio: 2 })
check(w.asked.join() === 'friends::score', 'friends ' + w.asked.join())
check(w.drawn.join('|').indexOf('text:1|') > 0 && w.drawn.indexOf('text:High') > 0 && w.drawn.indexOf('text:42') > 0 && w.drawn.indexOf('text:Other') < 0, 'drawn ' + w.drawn.join('|'))
w.send({ nsgo: 'ranking', key: 'score', ticket: 'T', ratio: 2 })
check(w.asked[1] === 'group:T:score', 'a share ticket ranks the group ' + w.asked[1])
var d = context('douyin', [{ nickname: 'D', KVDataList: [{ key: 'score', value: '{"ttgame":{"score":8}}' }] }])
d.send({ nsgo: 'ranking', key: 'score', ratio: 1 })
check(d.asked.join() === 'relation:friend:score' && d.drawn.indexOf('text:8') > 0, 'Douyin ' + d.asked.join() + ' ' + d.drawn.join('|'))`)
}

// TestMiniGameFriendRankingDeclaresTheOpenDataContext checks that only a game whose nsgo.yaml sets minigame.friend_ranking gets the open data context, as declaring one forbids toDataURL on the game's canvases.
func TestMiniGameFriendRankingDeclaresTheOpenDataContext(t *testing.T) {
	for _, ranking := range []bool{false, true} {
		dir := t.TempDir()
		p := &project{Dir: t.TempDir(), Name: "Demo", ID: "dev.demo"}
		p.MiniGame.FriendRanking = ranking
		if _, err := writeMiniGame(p, miniGamePlatforms[0], dir, []byte("module"), false); err != nil {
			t.Fatal(err)
		}
		game, _ := os.ReadFile(filepath.Join(dir, "game.json"))
		config, _ := os.ReadFile(filepath.Join(dir, "nsgo", "config.js"))
		_, err := os.Stat(filepath.Join(dir, miniGameOpenData, "index.js"))
		declared := strings.Contains(string(game), `"openDataContext": "nsgo-open"`)
		configured := strings.Contains(string(config), `"openData": "nsgo-open"`)
		if declared != ranking || configured != ranking || (err == nil) != ranking {
			t.Errorf("friend_ranking %v: game.json declares %v, config.js names %v, index.js written %v", ranking, declared, configured, err == nil)
		}
	}
}

// TestMiniProgramPageSharesWhereTheMenuIsReached loads the page with pageShares true and false: only the first defines onShareAppMessage, which answers the app's card, or nothing before the app starts or when the host has no card for it.
func TestMiniProgramPageSharesWhereTheMenuIsReached(t *testing.T) {
	src, err := miniprogramRuntime.ReadFile("miniprogram/common/pages/index/index.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, shares := range []bool{true, false} {
		vm := jsvm.New()
		vm.Set("shares", shares)
		runJS(t, vm, `var pageDef
function Page(d) { pageDef = d }
function require() { return { start() { return new Promise(function () {}) }, pageShares() { return shares } } }`)
		runJS(t, vm, string(src))
		got := runJS(t, vm, `typeof pageDef.onShareAppMessage === 'function' ? JSON.stringify([pageDef.onShareAppMessage.call({}) === undefined, pageDef.onShareAppMessage.call({ app: { shareMessage: function () { return undefined } } }) === undefined, pageDef.onShareAppMessage.call({ app: { shareMessage: function () { return { path: '/p' } } } })]) : 'none'`)
		want := "none"
		if shares {
			want = `[true,true,{"path":"/p"}]`
		}
		if got != want {
			t.Errorf("pageShares %v: onShareAppMessage %s, want %s", shares, got, want)
		}
	}
}
