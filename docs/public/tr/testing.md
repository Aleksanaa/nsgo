---
title: Test
description: Bir uygulamayı kullanıcının kullandığı gibi, pencere olmadan veya yerel bir pencerede test edin.
group: Araç zinciri
order: 56
---

## Bir test

`nsgotest` uygulamayı pencere olmadan başlatır. Bir test denetimleri metin, rol veya test kimliğiyle bulur ve onları bir insan gibi kullanır:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain`, aynı testlerin gerçek platformlarda çalışmasını sağlayan `nsgotest.Main`'i çağırmalıdır. Testlerin çevresinde hazırlık ve temizlik için `MainFunc` kullanın:

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Bir fonksiyonla başlatılan uygulama, `nsgo.Run(func(app *core.Scope) {...})`, `nsgotest.StartApp` ile test edilir. Bir ajan da sizin için [test kaydedebilir](debugging.md#test-kaydetmek).

## Görünümleri bulmak

| Seçici | Bulduğu |
| --- | --- |
| `text:Save` | O metni gösteren bir görünüm |
| `id:save` | Bir görünümün `TestID`'si |
| `role:header Inbox` | Adıyla bir rol |
| `label:Delete` | Erişilebilir bir etiket |
| `id:list >> text:Milk` | Başka bir eşleşmenin içindeki eşleşme |

`app.Find` tek eşleşmeyi döndürür, `app.Exists` denetler, `app.Texts` metni listeler.

## Adımlar

- **Basmak ve yazmak**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **İşaretçi**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Odak**: `Focus`, ardından `Key("Return")`.
- **Menüler ve uyarılar**: `ChooseMenu`, `ChoosePopup`; `Alerts()` uyarıları listeler ve `Answer` bir eylem seçer. Yanıtlanmayan bir uyarı iptal eylemini alır.
- **Pencereler**: `Surfaces()` pencereleri, panelleri ve tepsi simgelerini listeler; `Surface("title:Settings")` birinde işlem yapar. `CloseWindow` ve `RequestQuit` kapatmayı test eder.
- **Sistem**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut` ve uygulamanın yaptığı istekler, örneğin `app.Shares`.
- **Oyun kumandaları**: `ConnectGamepad`, `SetGamepadButton` ve `SetGamepadAxis`.
- **Uygulama tarafından**: `app.Post(fn)` kodu uygulamanın goroutine'inde çalıştırır.

Her adım uygulama durulana ve animasyonları bitene kadar bekler.

### Sahteler

- `nsgotest.NewHTTPTransport`, pencere olmadan ve web'de HTTP isteklerini süreç içinde yanıtlar.
- `nsgotest.Storage` kayıtlı verilerle başlar; `nsgotest.Environment` platformu, görünümü, deyimi ve daha fazlasını ayarlar; `nsgotest.Locale` ve `nsgotest.Idiom` tek bir şeyi ayarlar.
- Penceresiz çalıştırmalar telefon deyimini kullanır; masaüstü yerleşimleri için `nsgotest.Idiom(core.IdiomDesktop)` geçirin.

## Zaman

Uygulama, 2026-01-01'de başlayan ve yalnızca test ilerlettiğinde ilerleyen bir test saatinde çalışır. `app.Advance(d)` zamanlayıcıları vakti geldikçe çalıştırır. `app.FastForward(d)` ileri atlar.

- Uygulamada zamanı `time.Now()` yerine `cx.Now()` ve `cx.WallTime()` ile alın; böylece testler onu kaydırabilir.
- Diğer goroutine'lerin işini `app.WaitFor`, `WaitForGone` veya `WaitUntil` ile bekleyin; zaman aşımları gerçek zamandır.
- `nsgotest.WallTime(t0)`, ona bağlı ekranlar için bugünün tarihini ayarlar.
- `nsgotest.ManualFrames()`, animasyonları `Advance` ile yarı yolda inceleyebilmeniz için durdurur.

## Testleri çalıştırmak

```sh
nsgo test
```

- `-run` testleri seçer; `-failfast` ilk hatada durur.
- `-junit report.xml` bir rapor yazar; `-trace` her adımın güncellemelerini yazdırır.
- `-bench` kıyaslamaları çalıştırır; `-json`, `go test` çıktısını aktarır.
- `nsgo test . ./cmd/...` paket desenleri alır; desen yoksa altındaki her şeyi test eder.
- `--`'den sonraki bayraklar `go test`'e gider: `nsgo test ./pkg -- -count=3`.
- Yoldan önce gelen `-timeout 20m`, Go'nun paket başına zaman sınırını ayarlar; `-timeout 0` sınırı kaldırır. Belirtilmezse Go'nun varsayılanı geçerlidir. Yoldan sonra gelen `-- -timeout=30m` önceliklidir.
- `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s` ile fuzz testi yapın.

Sinyallere ve kapsamlara yalnızca uygulamanın goroutine'inden dokunun; çalışanlardan `cx.Post` kullanın. Testler ihlalleri yakalar.

## Bir platformda çalıştırmak

Aynı testler, platformun kendi girişiyle gerçek bir pencerede çalışır:

```sh
nsgo test -target macos
```

Hedefler: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android` veya `all`.

- `app.Screenshot("en/library")` bir PNG'yi `.nsgo/test/screenshots/<target>/` altına kaydeder. `app.Capture()` görseli döndürür.
- Test pencereleri, üzerinde çalıştığınız uygulamanın odağını çalmaz. Bir test gerektirdiğinde `-activate` buna izin verir.
- Telefonlarda testler uygulamanızın yanına kurulur ve sonra kaldırılır.
- `-timeout` her testin süresini ayarlar, varsayılan üç dakika.
- `-env KEY=VALUE` testlere bir değişken geçirir, telefonda bile.
- `nsgotest.Measure()` hız ölçmek için gerçek saatte çalışır; `app.Mark` ölçümleri etiketler ve `nsgotest.ProcessMemory()` belleği okur.
- Bir web görünümünde `page.SendInput(core.WebClick(...))` gerçek tıklamalar ve tuşlar gönderir; `Env.CanSendWebInput` platformun neyi desteklediğini söyler.

NSGo bayraklarını dizinden önce koyun: `nsgo test -target web ./app`.

## Penceresiz çizimler

`nsgotest.Render`, bir tuvalin kaydedilmiş çizimini pikselleri karşılaştırmak için pencere olmadan bir görsele dönüştürür:

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` masaüstünde sistemin gerçek metin ölçümlerini kullanır.
- `GPUReadPixels` bir GPU görünümünün piksellerini okur; yazılım GPU'su tek bir mimaride kesindir, bu yüzden makineler arasında küçük bir tolerans bırakın.
- `nsgotest.NoGPU()` GPU'suz yedek yolu test eder.
- `nsgotest.TranslateShader` bir shader'ın her arka uç için derlendiğini denetler.

## Widget'lar ve Live Activity'ler

`nsgotest.Widgets(true)` uygulamanın yayınladıklarını kaydeder; `app.Widgets()` zaman çizelgelerini okur. `nsgotest.LiveActivities(true)` Live Activity'leri kaydeder; `app.LiveActivities()` onları okur. `false` geçirmek kullanılamaz durumu test eder.

## Medya raporları

`app.Play(selector, core.VideoInfo{Duration: time.Second})` bir videonun yüklendiğini bildirir. `app.NowPlaying()` uygulamanın sistemin medya denetimlerine yayınladığını okur ve `app.MediaCommand` ona bir komut gönderir.

## TSX testleri

Bir NSGo TSX uygulamasının `*.test.tsx` dosyaları Go testleriyle birlikte çalışır; [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) bölümüne bakın.
