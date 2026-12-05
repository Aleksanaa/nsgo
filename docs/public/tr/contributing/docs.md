---
title: Belgeler ve web sitesi
description: Bu belgelerin bir sayfasını yazın, çevirin, web sitesini çalıştırın ve ajanların skill'ini güncel tutun.
group: Katkıda bulunma
order: 113
---

## Bir sayfa

Bu belgeler, GitHub'da olduğu gibi okunabilen `docs/public/` içindeki Markdown'dır. Her dilin klasörü `en/`'i yol yol yansıtır; bir dilde eksik olan bir sayfa İngilizcesini bir uyarıyla gösterir. Her sayfa bir ön bilgi bloğuyla başlar:

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group`, sayfanın kenar çubuğundaki grubudur, sayfanın dilinde; `order` onu yerleştirir. Gruplar okuyucunun yolunu izler: öğreticiler, temel kavramlar, bileşenler, araç zinciri, platform özellikleri, derleme ve yayınlama, ardından bileşen yazma ve katkıda bulunma. Giriş gibi grubu olmayan bir sayfa bunlardan önce gelir.
- Yerleşim başlığı ve açıklamayı gösterir, bu yüzden gövde `##` ile başlar.

Sayfaları göreli `.md` bağlantılarıyla bağlayın (`[Test](testing.md#bir-platformda-çalıştırmak)`); site onları kendi URL'lerine dönüştürür. Her sayfa tek bir soruyu yanıtlar; NSGo'nun içte nasıl çalıştığı `docs/architecture/` içinde kalır.

## Bir sayfa yazmak

Okuyucular önlerindeki görevi bulmak için göz gezdirir, bu yüzden bir sayfa çoğunun ihtiyaç duyduğuyla başlar ve gerisini sonraya bırakır:

1. **Önce olağan durum.** Çalışan en kısa komut veya kodla, bir iki cümlelik bağlamla açın; deneysel veya zorunlu olan burada söylenir.
2. **Bölüm başına bir görev.** Her `##`'i okuyucunun yapmak istediğine göre adlandırın ("Önizleme ve yükleme"); ne yaptığına dair bir cümle, kodu, sonra kısa maddeler.
3. **Düzyazı yerine tablolar ve listeler**: seçenekler, platformlar, sınırlar ve neyin nerede çalıştığı için. Bir paragraf birkaç cümlede tek bir fikir taşır.
4. **Kısa ve sade.** Gündelik sözcüklerle kısa cümleler; okuyucunun özlemeyeceğini çıkarın. Aracın nasıl karar verdiği, zaman sınırları ve nadir uç durumlar `docs/architecture/`, kod yorumları ve skill içinde kalır.

Okuyucunun ayrı ayrı aradığı iki şeyi kapsayan bir sayfayı, mini programlar ve mini oyunlar gibi bölün. Diğer sayfaların, skill'in veya README'lerin bağlantı verdiği başlıkları koruyun.

## Web sitesi

`website/` içindeki web sitesi, `website/site.config.ts` içindeki ayarlardan, bir Astro tümleştirmesi olan [nsgo-website](https://github.com/nsgo-dev/nsgo-website) tarafından derlenir. [Bun](https://bun.com) 1.4 veya daha yenisi gerekir:

```sh
cd website
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

`website/README.md` sitenin nasıl derlenip yayınlandığını anlatır.

## Ajanlar için

Web sitesi İngilizce sayfaları dil modelleri için de yayınlar: `/llms.txt` onları listeler, `/llms-full.txt` hepsini, `/docs/<page>.md` birini, mutlak bağlantılarla ve kod bloğu işaretleri olmadan içerir (`src/lib/llms.ts`). Kendi adımları olmadan sayfaları izlerler.

`skills/nsgo/`, ajanların `bunx skills add nsgo-dev/nsgo` ile kurduğu skill'dir: bir uygulamanın izlediği kurallarla `SKILL.md` ve bir görev gerektirdiğinde okunan `references/`. Bir uygulamanın yazdıkları, aracın komutları, test veya paketleme değiştiğinde onu belgelerle aynı değişiklikte güncelleyin; bir ajanın izlemesi gerekenlerle sınırlı tutun ve gerisi için belgelere bağlantı verin. `go tool nsgo test -run TestSkills .` ön bilgisini, bağlantılarını ve andığı her NSGo adını denetler.
