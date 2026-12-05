---
title: Basis kode
description: Lokasi setiap bagian NSGo, dan dokumen yang menjelaskan alasannya.
group: Berkontribusi
order: 111
---

NSGo adalah satu modul Go. Aplikasi mengimpor paketnya dari atas; backend setiap platform ada di bawah dan mengubah perubahan menjadi view native.

## Paket

| Paket | Isinya |
| --- | --- |
| `nsgo` (akar) | `nsgo.Run` dan `nsgo.NewView` |
| `core` | API aplikasi: elemen, gaya, sinyal, dan layanan; tata letak dan teks |
| `base` | Komponen tanpa gaya |
| `ui` | Komponen `base` dengan tampilan |
| `mobile`, `desktop` | Yang hanya dimiliki ponsel atau desktop |
| `nsgotest` | Tes yang bertindak seperti pengguna |
| `internal/engine`, `internal/driver`, `internal/layout` | Mesin, protokol mount, dan tata letak |
| `internal/platform/<target>` | Backend satu target |
| `cmd/nsgo` | Alat `nsgo` |
| `examples/` | Galeri dan aplikasi lain |

Paket hanya mengimpor ke bawah; `internal/moduletest/layering_test.go` memeriksanya.

## Dokumen desain

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) memetakan paket, thread, dan alur data, serta mendaftar subjek di `docs/architecture/`. Baca subjek yang Anda ubah lebih dulu.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) memuat aturan yang diikuti setiap perubahan. Yang utama:

- Setiap API punya satu rumah: `core`, `base`, `ui`, `mobile`, atau `desktop`.
- `base` tidak punya tampilan; komponen `ui` adalah bentuk `base`-nya dengan tampilan.
- Tidak ada yang berubah sendiri berdasarkan perangkat di `core` atau `base`.
- View native, sama di setiap platform: yang dimiliki satu platform, ditiru yang lain.
- Tanpa C yang ditulis tangan, dan hanya macOS, Xcode, dan Go untuk build.

Yang belum ada tercantum di [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
