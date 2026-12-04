---
title: Yerel kod
description: Saf Go'dan Objective-C, Win32, GTK, Java ve DOM'a kadar her platformda sistem API'lerini çağırın, kütüphane dağıtın ve kendi görünümlerinizi gösterin ya da uygulamayı kendi yerel projenize koyun.
group: Araç zinciri
order: 23
---

NSGo'nun kendine ait bir eklenti biçimi yoktur. Platform kodu yazmadan önce hizmeti NSGo'nun API'leri arasında arayın ([Platform hizmetleri](services.md)), ardından bunu yapan saf Go bir kütüphane arayın. Geriye kalan, her hedef için derlenen dosyalara, o hedefin Go programının ulaşabildiği yollarla yazılır:

| Hedef | Sistem çağrıları | Kendi kütüphaneniz | Kendi görünümünüz (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego ve `objc` paketi | [`nsgo-natives.yaml`](native-libraries.md) içinde bir dylib ya da framework | Bir `NSView` ya da `UIView` |
| Windows | `syscall`, COM | `nsgo-natives.yaml` içinde bir DLL | Bir alt pencere |
| Linux | purego | `nsgo-natives.yaml` içinde bir `.so` | Bir `GtkWidget` |
| Android | Bir Java sınıfı üzerinden | [`android.classes`](building/configuration.md#android-yerel-sınıfları) içinde Java | Bir `View` sınıfı |
| Web | `syscall/js`; sayfanın barındırıcı modülü | Barındırıcı modülün içe aktardığı JavaScript | Bir DOM öğesi |
| HarmonyOS, watchOS, mini programlar, terminal | Yalnızca saf Go | — | — |

Bunların hiçbirinin yapamadığı, örneğin izin dışındaki bir Android manifest girdisi ya da NSGo'nun yazmadığı bir Apple entitlement'ı, uygulamayı [gömen](embedding.md) kendi yerel projenize düşer.

## Saf Go

Go programı her hedefte uygulamanın sürecinde, Android'de ise Java çalışma zamanının yanında kendi sürecinde çalışır; her iki durumda da uygulamanın ağ iznine sahiptir. Yalnızca standart kütüphaneyi ve saf Go paketlerini kullanan bir Go kütüphanesi, NSGo'nun haberi olmadan her hedef için derlenir; bu yüzden iş bir protokol, dosya biçimi ya da codec olduğunda bunu tercih edin.

Örneğin bir DLNA denetleyicisi saf Go'dur: SSDP'nin `M-SEARCH` iletisini UDP multicast ile gönderip yanıtları okuyarak oynatıcıları bulur, onları HTTP üzerinden SOAP istekleriyle denetler ve oynattıkları medyayı `net/http` ile sunabilir. Yine de iki platform kuralı geçerlidir:

- iOS'ta ve macOS 15'ten itibaren kullanıcı uygulamanın yerel ağa erişmesine izin vermelidir: ilk aramadan önce [`core.PermissionLocalNetwork`](permissions.md) isteyin ve bunu `apple.info` içindeki `NSLocalNetworkUsageDescription` ile açıklayın. Bir iOS uygulamasından multicast göndermek ayrıca Apple'ın `com.apple.developer.networking.multicast` entitlement'ını gerektirir; bağımsız bir derleme bunu henüz yazmaz, gömen barındırıcı kendi hedefine ekler.
- Android, multicast'i bir uygulamaya yalnızca uygulama bir Wi-Fi multicast kilidi tuttuğu sürece iletir ve Go süreci bu kilidi alamaz. Bir `M-SEARCH` iletisinin yanıtları unicast ile gelir ve kilit gerektirmez; oynatıcının kendi duyuruları ise gerektirir ve bu kilidi bir Java sınıfı alabilir ([Android](#android)).

## Platform kodu

Her hedefin kodunu, derleme etiketlerinin seçtiği dosyalara, örneğin `cast_darwin.go`, `cast_windows.go` ve `cast_android.go` dosyalarına, uygulamanın çağırdığı tek bir Go API'sinin arkasına koyun. Uygulama kodu hiçbir hedefte cgo kullanamaz.

Uygulamanın kendi kodu platformun ana iş parçacığında değil, motorun goroutine'inde çalışır; bu yüzden yalnızca ana iş parçacığının çağırabileceği bir API, fabrikası ve yöntemleri ana iş parçacığında çalışan bir yerel bileşenden geçer. Onu `nsgo.Run(root, nsgo.Component(name, factory))` ile kaydedin ve `core.Native` ile gösterin: `Props` değiştiğinde `SetProp`'a, `Ref.Command` `Command`'a, bileşenin `NativeContext.Emit` ile gönderdiği de `OnEvent`'e ulaşır. Gösterecek bir şeyi olmayan bileşen sıfır boyut alır. Hedefler arasında yalnızca `View`'in döndürdüğü değişir; galerinin [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) dosyaları her hedefte bir kaydırıcı kurar.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS ve tvOS

Objective-C sınıflarına purego'nun `objc` paketiyle ulaşın; Go programı uygulamanın sürecidir.

```go
//go:build darwin

import "github.com/ebitengine/purego/objc"

var sel = objc.RegisterName

func newLabel(cx *core.NativeContext) core.NativeComponent {
	view := objc.ID(objc.GetClass("UILabel")).Send(sel("new")) // NSTextField on macOS
	cx.SetSize(core.Size{Width: 220, Height: 28})
	return &label{view: view, cx: cx} // View returns view
}
```

`objc.RegisterClass`, geri çağrıların ihtiyaç duyduğu hedefleri ve delegate'leri oluşturur. Yalnızca Swift'in ulaşabildiği şeyler için Xcode ile `@_cdecl` ile C işlevleri dışa aktaran dinamik bir framework derleyin, ikili dosyasını bir Go paketinin `nsgo-natives.yaml` dosyasında `ios` ve `ios_simulator` altında (macOS'ta dylib olarak `macos_arm64` altında) bildirin ve yürütülebilir dosyanın yanındaki `Frameworks` dizininden `purego.Dlopen` ile yükleyin ([Yerel kütüphaneler](native-libraries.md#paketleme-ve-yükleme)).

### Windows

Win32'yi `syscall.NewLazyDLL` ile, COM'u arayüzlerinin vtable'larıyla çağırın. Bir bileşenin görünümü, kendi pencere sınıfınızla `CreateWindowExW` kullanılarak oluşturulan ve öğesini izleyen bir alt penceredir. Kendi DLL'iniz `nsgo-natives.yaml` içinde `windows_x64` ve `windows_arm64` altına girer ve yürütülebilir dosyanın yanından yüklenir.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Sistem kütüphanelerini `purego.Dlopen` ile yükleyin ve işlevlerini `purego.RegisterLibFunc` ile bağlayın; NSGo da GTK 4'ü bu şekilde yükler ve bir bileşenin görünümü bir `GtkWidget` işaretçisidir. Kendi kütüphaneniz `nsgo-natives.yaml` içinde `linux_x64` ve `linux_arm64` altına girer; bu dosyanın `linux` bölümü ihtiyaç duyduğu dağıtım paketlerini adlandırır ([Linux paketleri](native-libraries.md#linux-paketleri)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Go programı Java'yı doğrudan çağıramaz: Java kodu ona, Java çalışma zamanının yansıma ile kurduğu bir `View` alt sınıfı olarak ulaşır. Go bileşeninin `View` yöntemi sınıfın adını döndürür.

```java
package com.example.cast;

public final class CastView extends android.view.View {
	public interface OnFoundListener { void onFound(String location); }

	public CastView(android.content.Context context) { super(context); }

	public void setOnFoundListener(OnFoundListener l) { /* keep it, call it */ }
	public void setRenderer(String location) { /* a prop */ }
	public void search(double seconds) { /* a command */ }
}
```

```go
//go:build android

type castView struct{}

func (castView) View() any           { return "com.example.cast.CastView" }
func (castView) SetProp(string, any) {}
func (castView) Command(string, any) {}
func (castView) Close()              {}
```

- Bir prop, sınıfın kendi adını taşıyan tek argümanlı `set` yöntemini çağırır: `renderer`, `setRenderer`'ı çağırır. Değerler JSON gibi aktarılır.
- `ref.Command("search", []any{5.0})`, parametreleri bu argümanları alan genel `search` yöntemini çağırır.
- Sınıfın bildirdiği her `setOn…Listener` bir dinleyici alır; geri çağrıları yöntemlerinin adıyla ve argümanları liste olarak `OnEvent`'e ulaşır: `onFound`, `[]any{location}` getirir.
- Sınıfın `Context` alan genel bir yapıcısı vardır ve yalnızca öğesi ağaçtayken yaşar.

Sınıfı ve kullandığı Java kütüphanelerini D8 (`--min-api 28`) ile bir `.dex` ya da DEX JAR olarak derleyin ve `nsgo.yaml` içinde `android.classes` altında listeleyin; çalışma zamanınınkilerin ötesinde gereken manifest izinlerini de `android.permissions` altına yazın. Çalışma zamanı, multicast kilidinin gerektirdiği `CHANGE_WIFI_MULTICAST_STATE` iznini zaten bildirir. DEX'i hazırlamak Android araç zincirini gerektirir; uygulamayı derlemek gerektirmez.

```yaml
android:
  classes: [java/cast.jar]
```

[Android yerel örneği](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native), Go prop'u alan bir sınıfı gösterir.

### Web

Uygulama sayfadaki WebAssembly'dir; bu yüzden `syscall/js` tarayıcının API'lerine ulaşır ve bir bileşenin görünümü bir DOM öğesidir. Kendi JavaScript'iniz, `nsgo.yaml` içinde `web.host`'un adlandırdığı modüle girer: onun `createHost(player)` işlevi, uygulamayı gömen bir sayfanın yaptığı gibi `cx.CallHost` ve `cx.PostHost` çağrılarını yanıtlayan barındırıcıyı döndürür ([Gömme](embedding.md#web)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, mini programlar ve terminal

Bu hedefler bir uygulamanın kendi yerel bileşenlerini barındırmaz ve bildirdiği kütüphaneleri yüklemez: NSGo'nun API'lerinin kapsamadığı şeyler orada saf Go'dur. Bir mini programın `core.Native` öğesi `OnError` üzerinden `errors.ErrUnsupported` bildirir.

## Uygulamanın çevresinde bir yerel proje

Uygulamanın bağımsız bir derlemenin bildiremeyeceği bir şeye ihtiyacı olduğunda onu `-embed` ile derleyin ve kendi Xcode, Gradle ya da Go projenize veya bir web sayfasına koyun. Barındırıcı yerel kodu kendi dilinde yazar, her görünüme yerel bileşenler kaydeder ve uygulamayı [barındırıcı kanalı](embedding.md#barındırıcı-kanalı) üzerinden yanıtlar: `cx.CallHost` ve `cx.PostHost` barındırıcının işleyicilerini çağırır, `cx.OnHostEvent` de onun gönderdiklerini alır. [Gömme](embedding.md) sayfası her barındırıcıyı gösterir.
