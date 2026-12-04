---
title: Kode native
description: Panggil API sistem, kirim pustaka, dan tampilkan view Anda sendiri di setiap platform, dari Go murni hingga Objective-C, Win32, GTK, Java, dan DOM, atau letakkan aplikasi di proyek native Anda sendiri.
group: Perangkat bantu
order: 23
---

NSGo tidak punya format plugin sendiri. Sebelum menulis kode platform, cari layanannya di antara API NSGo ([Layanan platform](services.md)), lalu pustaka Go murni yang mengerjakannya. Sisanya masuk ke berkas yang dibangun untuk setiap target, melalui apa yang dapat dijangkau program Go target itu:

| Target | Panggilan sistem | Pustaka Anda sendiri | View Anda sendiri (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego dan paket `objc`-nya | Dylib atau framework di [`nsgo-natives.yaml`](native-libraries.md) | `NSView` atau `UIView` |
| Windows | `syscall`, COM | DLL di `nsgo-natives.yaml` | Jendela anak |
| Linux | purego | `.so` di `nsgo-natives.yaml` | `GtkWidget` |
| Android | Melalui kelas Java | Java di [`android.classes`](building/configuration.md#kelas-native-android) | Kelas `View` |
| Web | `syscall/js`; modul host halaman | JavaScript yang diimpor modul host | Elemen DOM |
| HarmonyOS, watchOS, program mini, terminal | Hanya Go murni | — | — |

Apa yang tidak bisa dilakukan semua cara ini, seperti entri manifes Android selain izin atau entitlement Apple yang tidak ditulis NSGo, menjadi bagian proyek native Anda sendiri yang [menyematkan](embedding.md) aplikasi.

## Go murni

Program Go berjalan di proses aplikasi pada setiap target, dan di Android dalam prosesnya sendiri di samping runtime Java, dengan izin jaringan aplikasi di kedua kasus. Pustaka Go yang hanya memakai pustaka standar dan paket Go murni dapat dibangun untuk setiap target tanpa NSGo mengetahuinya, jadi utamakan pustaka seperti itu bila pekerjaannya berupa protokol, format berkas, atau codec.

Pengontrol DLNA, misalnya, adalah Go murni: ia menemukan renderer dengan mengirim `M-SEARCH` SSDP lewat multicast UDP dan membaca balasannya, mengendalikannya dengan permintaan SOAP lewat HTTP, dan dapat menyajikan media yang diputarnya dengan `net/http`. Dua aturan platform tetap berlaku:

- Di iOS, dan di macOS sejak 15, pengguna harus mengizinkan aplikasi menjangkau jaringan lokal: minta [`core.PermissionLocalNetwork`](permissions.md) sebelum pencarian pertama dan jelaskan di `NSLocalNetworkUsageDescription` pada `apple.info`. Mengirim multicast dari aplikasi iOS juga memerlukan entitlement `com.apple.developer.networking.multicast` dari Apple, yang belum ditulis oleh build mandiri; host penyemat menambahkannya ke target miliknya.
- Android hanya mengirimkan multicast ke aplikasi selama aplikasi memegang kunci multicast Wi-Fi, yang tidak dapat diambil proses Go. Balasan atas `M-SEARCH` datang lewat unicast dan tidak memerlukannya; pengumuman renderer sendiri memerlukan kunci itu, yang dapat diambil oleh kelas Java ([Android](#android)).

## Kode platform

Letakkan kode setiap target di berkas yang dipilih tag build-nya, seperti `cast_darwin.go`, `cast_windows.go`, dan `cast_android.go`, di balik satu API Go yang dipanggil aplikasi. Kode aplikasi tidak dapat memakai cgo di target mana pun.

Kode aplikasi sendiri berjalan di goroutine engine, bukan di thread utama platform, jadi API yang hanya boleh dipanggil thread utama harus lewat komponen native, yang factory dan metodenya berjalan di thread utama. Daftarkan dengan `nsgo.Run(root, nsgo.Component(name, factory))` dan tampilkan dengan `core.Native`: `Props`-nya sampai ke `SetProp` saat berubah, `Ref.Command` sampai ke `Command`, dan apa yang dikirim komponen dengan `NativeContext.Emit` sampai ke `OnEvent`. Komponen yang tidak menampilkan apa pun berukuran nol. Hanya nilai kembalian `View` yang berbeda antartarget, dan [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) milik galeri membangun satu slider di masing-masing.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS, dan tvOS

Jangkau kelas Objective-C dengan paket `objc` milik purego; program Go adalah proses aplikasi.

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

`objc.RegisterClass` membuat target dan delegate yang dibutuhkan callback. Untuk yang hanya dapat dijangkau Swift, bangun framework dinamis dengan Xcode yang mengekspor fungsi C dengan `@_cdecl`, deklarasikan biner-nya di bawah `ios` dan `ios_simulator` (atau sebagai dylib di bawah `macos_arm64`) dalam `nsgo-natives.yaml` sebuah paket Go, lalu muat dengan `purego.Dlopen` dari direktori `Frameworks` aplikasi di samping executable ([Pustaka native](native-libraries.md#mengemas-dan-memuat)).

### Windows

Panggil Win32 melalui `syscall.NewLazyDLL`, dan COM melalui vtable antarmukanya. View komponen adalah jendela anak, dibuat dengan `CreateWindowExW` di bawah kelas jendela Anda sendiri, yang mengikuti elemennya. DLL Anda sendiri masuk ke `windows_x64` dan `windows_arm64` di `nsgo-natives.yaml` dan dimuat dari samping executable.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Muat pustaka sistem dengan `purego.Dlopen` dan ikat fungsinya dengan `purego.RegisterLibFunc`; NSGo sendiri sudah memuat GTK 4 dengan cara itu, dan view komponen adalah pointer `GtkWidget`. Pustaka Anda sendiri masuk ke `linux_x64` dan `linux_arm64` di `nsgo-natives.yaml`, yang bagian `linux`-nya menyebut paket distribusi yang dibutuhkannya ([Paket Linux](native-libraries.md#paket-linux)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Program Go tidak dapat memanggil Java secara langsung: kode Java menjangkaunya sebagai subkelas `View` yang dibangun runtime Java lewat refleksi. `View` komponen Go-nya mengembalikan nama kelas itu.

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

- Sebuah prop memanggil metode `set` satu argumen yang bernama sama di kelas itu: `renderer` memanggil `setRenderer`. Nilai dikirim seperti JSON.
- `ref.Command("search", []any{5.0})` memanggil metode publik `search` yang parameternya menerima argumen tersebut.
- Setiap `setOn…Listener` yang dideklarasikan kelas mendapat listener yang callback-nya sampai ke `OnEvent` dengan nama metodenya, dengan argumennya sebagai daftar: `onFound` membawa `[]any{location}`.
- Kelas itu punya konstruktor publik yang menerima `Context`, dan hanya ada selama elemennya berada di pohon.

Kompilasi kelas itu dan pustaka Java yang dipakainya dengan D8 (`--min-api 28`) menjadi `.dex` atau JAR DEX, lalu cantumkan di bawah `android.classes` dalam `nsgo.yaml`, dengan izin manifes yang dibutuhkannya di luar milik runtime di bawah `android.permissions`. Runtime sudah mendeklarasikan `CHANGE_WIFI_MULTICAST_STATE`, yang dibutuhkan kunci multicast. Menyiapkan DEX memerlukan toolchain Android; membangun aplikasi tidak.

```yaml
android:
  classes: [java/cast.jar]
```

[Contoh native Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) menunjukkan kelas dengan prop Go.

### Web

Aplikasi adalah WebAssembly di dalam halaman, jadi `syscall/js` menjangkau API browser, dan view komponen adalah elemen DOM. JavaScript Anda sendiri masuk ke modul yang disebut `web.host` di `nsgo.yaml`: `createHost(player)`-nya mengembalikan host yang menjawab `cx.CallHost` dan `cx.PostHost`, seperti halaman yang menyematkan aplikasi ([Penyematan](embedding.md#web)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, program mini, dan terminal

Target-target ini tidak menampung komponen native milik aplikasi dan tidak memuat pustaka yang dideklarasikannya: apa yang tidak dicakup API NSGo hanya bisa ditulis dengan Go murni di sana. `core.Native` di program mini melaporkan `errors.ErrUnsupported` melalui `OnError`.

## Proyek native di sekitar aplikasi

Bila aplikasi membutuhkan sesuatu yang tidak dapat dideklarasikan build mandiri, bangun dengan `-embed` dan letakkan di proyek Xcode, Gradle, atau Go milik Anda, atau di halaman web. Host menulis kode native dalam bahasanya sendiri, mendaftarkan komponen native ke setiap view, dan menjawab aplikasi melalui [saluran host](embedding.md#saluran-host): `cx.CallHost` dan `cx.PostHost` memanggil handler host, dan `cx.OnHostEvent` menerima apa yang dikirimnya. Halaman [Penyematan](embedding.md) menunjukkan setiap host.
