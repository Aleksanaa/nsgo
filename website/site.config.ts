// nsgo.dev's settings for nsgo-website, which builds the site from them:
// the header and footer, the home page and the docs of docs/public/.
// astro.config.mjs and the share-cards command read this file.
import { defineSite } from 'nsgo-website/config';
import { communityCopies } from './src/lib/community-copy';
import { docGroups } from './src/lib/docs';
import { gallery } from './src/gallery';
import { buildHomeSections } from './src/lib/home-sections';
import { latestVersion } from './src/lib/version';
import { SITE_LANGS, type SiteLang } from './src/locales';
import { platforms } from './src/platforms';
import { goApp } from './src/snippets';

const repo = 'https://github.com/nsgo-dev/nsgo';

const { pages, groups } = docGroups();
const platformCount = platforms.length;
const version = latestVersion();

const localizedCommunity = <K extends 'title' | 'navLabel' | 'navNote'>(key: K) =>
  Object.fromEntries(SITE_LANGS.map((lang) => [lang, communityCopies[lang][key]])) as Record<SiteLang, string>;

const benchmarksLabel = {
  en: 'Benchmarks',
  zh: '性能',
  'zh-tw': '效能',
  ja: 'ベンチマーク',
  ko: '벤치마크',
  es: 'Benchmarks',
  fr: 'Benchmarks',
  de: 'Benchmarks',
  pt: 'Benchmarks',
  ru: 'Бенчмарки',
  it: 'Benchmark',
  vi: 'Hiệu năng',
  id: 'Tolok ukur',
  tr: 'Kıyaslamalar',
};

export default defineSite({
  languages: [...SITE_LANGS],
  name: 'NSGo',
  title: {
    en: 'NSGo: write it once in Go, native on every platform',
    zh: 'NSGo：用 Go 写一次，在每个平台原生运行',
    'zh-tw': 'NSGo：用 Go 寫一次，在每個平台原生執行',
    ja: 'NSGo：Go で一度書けば、あらゆるプラットフォームでネイティブ動作',
    ko: 'NSGo: Go로 한 번 작성해 모든 플랫폼에서 네이티브로 실행',
    es: 'NSGo: escríbelo una vez en Go, nativo en cada plataforma',
    fr: 'NSGo : écrivez une fois en Go, natif sur chaque plateforme',
    de: 'NSGo: einmal in Go schreiben, nativ auf jeder Plattform',
    pt: 'NSGo: escreva uma vez em Go, nativo em toda plataforma',
    ru: 'NSGo: напишите один раз на Go — нативно на каждой платформе',
    it: 'NSGo: scrivi una volta in Go, nativo su ogni piattaforma',
    vi: 'NSGo: viết một lần bằng Go, chạy nguyên bản trên mọi nền tảng',
    id: 'NSGo: tulis sekali dengan Go, native di setiap platform',
    tr: 'NSGo: Go ile bir kez yazın, her platformda yerel çalışsın',
  },
  description: {
    en: 'NSGo is a cross-platform native UI framework. Write an app once in Go and run it on iOS and its App Clips, tvOS, watchOS, Android, macOS, Windows, Linux and the web with each platform’s own views, and, experimentally, on HarmonyOS, in WeChat, QQ, Alipay and Douyin mini programs and as WeChat and Douyin mini games.',
    zh: 'NSGo 是一个跨平台原生 UI 框架。用 Go 写一次应用，就能以各平台自己的视图运行在 iOS 及其轻 App（App Clip）、tvOS、watchOS、Android、macOS、Windows、Linux、Web 上，还能试验性地运行在鸿蒙、微信、QQ、支付宝和抖音小程序，以及微信和抖音小游戏中。',
    'zh-tw': 'NSGo 是一個跨平台原生 UI 框架。以 Go 撰寫一次應用，即可透過各平台自身的原生視圖執行於 iOS 及其輕 App（App Clip）、tvOS、watchOS、Android、macOS、Windows、Linux 與 Web；亦可實驗性地執行於鴻蒙、微信、QQ、支付寶與抖音小程式，以及微信與抖音小遊戲。',
    ja: 'NSGo はクロスプラットフォームのネイティブ UI フレームワークです。Go で一度書けば、iOS と App Clips、tvOS、watchOS、Android、macOS、Windows、Linux、Web で各プラットフォーム本来のビューで動作し、実験的に HarmonyOS、WeChat・QQ・Alipay・Douyin のミニプログラム、WeChat・Douyin のミニゲームでも動きます。',
    ko: 'NSGo는 크로스 플랫폼 네이티브 UI 프레임워크입니다. Go로 앱을 한 번 작성하면 각 플랫폼의 고유 뷰로 iOS 및 App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, 웹에서 실행되며, 실험적으로 HarmonyOS, WeChat·QQ·Alipay·Douyin 미니 프로그램, WeChat·Douyin 미니 게임에서도 동작합니다.',
    es: 'NSGo es un framework de UI nativo multiplataforma. Escribe una app una vez en Go y ejecútala en iOS y sus App Clips, tvOS, watchOS, Android, macOS, Windows, Linux y web con las vistas propias de cada plataforma, y, de forma experimental, en HarmonyOS, en miniprogramas de WeChat, QQ, Alipay y Douyin y como minijuegos de WeChat y Douyin.',
    fr: 'NSGo est un framework d’interface native multiplateforme. Écrivez une app une fois en Go et exécutez-la sur iOS et ses App Clips, tvOS, watchOS, Android, macOS, Windows, Linux et le web avec les vues natives de chaque plateforme, et, à titre expérimental, sur HarmonyOS, dans les mini-programmes WeChat, QQ, Alipay et Douyin et en mini-jeux WeChat et Douyin.',
    de: 'NSGo ist ein plattformübergreifendes natives UI-Framework. Schreibe eine App einmal in Go und führe sie mit den eigenen Views jeder Plattform auf iOS samt App Clips, tvOS, watchOS, Android, macOS, Windows, Linux und im Web aus – und experimentell auf HarmonyOS, in WeChat-, QQ-, Alipay- und Douyin-Mini-Programmen und als WeChat- und Douyin-Mini-Spiele.',
    pt: 'NSGo é um framework de UI nativa multiplataforma. Escreva um app uma vez em Go e rode-o no iOS e App Clips, tvOS, watchOS, Android, macOS, Windows, Linux e web com as views de cada plataforma, e, experimentalmente, no HarmonyOS, nos miniprogramas WeChat, QQ, Alipay e Douyin e como minijogos WeChat e Douyin.',
    ru: 'NSGo — кроссплатформенный нативный UI-фреймворк. Напишите приложение один раз на Go и запускайте его на iOS и App Clips, tvOS, watchOS, Android, macOS, Windows, Linux и в вебе с нативными компонентами каждой платформы, а экспериментально — на HarmonyOS, в мини-программах WeChat, QQ, Alipay и Douyin и как мини-игры WeChat и Douyin.',
    it: 'NSGo è un framework UI nativo multipiattaforma. Scrivi un’app una volta in Go ed eseguila su iOS e App Clips, tvOS, watchOS, Android, macOS, Windows, Linux e web con le viste di ogni piattaforma, e, in via sperimentale, su HarmonyOS, nei mini-programmi WeChat, QQ, Alipay e Douyin e come mini-giochi WeChat e Douyin.',
    vi: 'NSGo là framework giao diện gốc đa nền tảng. Viết ứng dụng một lần bằng Go và chạy trên iOS cùng App Clips, tvOS, watchOS, Android, macOS, Windows, Linux và web bằng thành phần gốc của từng nền tảng, cùng ở mức thử nghiệm trên HarmonyOS, mini program WeChat, QQ, Alipay, Douyin và mini game WeChat, Douyin.',
    id: 'NSGo adalah framework UI native lintas platform. Tulis aplikasi sekali dengan Go lalu jalankan di iOS beserta App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, dan web menggunakan tampilan asli tiap platform, serta secara eksperimental di HarmonyOS, program mini WeChat, QQ, Alipay, dan Douyin, dan game mini WeChat dan Douyin.',
    tr: 'NSGo çapraz platform yerel bir UI çerçevesidir. Bir uygulamayı Go ile bir kez yazın; iOS ve App Clips, tvOS, watchOS, Android, macOS, Windows, Linux ve web’de her platformun kendi görünümleriyle, ayrıca deneysel olarak HarmonyOS’ta, WeChat, QQ, Alipay ve Douyin mini programlarında ve WeChat ile Douyin mini oyunları olarak çalıştırın.',
  },
  logo: './src/assets/logo.svg',
  favicon: '/icon.png',
  appleTouchIcon: '/apple-touch-icon.png',
  repo,
  changelog: 'community/?category=release',
  share: {
    // Allow two-line localized headlines to fit cleanly without clipping the gradient span in 1200x630 share cards.
    css: `
      body { grid-template-columns: minmax(0, 1fr) 360px; gap: 36px; padding: 64px 56px 64px 68px; }
      h1 { font-size: 46px; line-height: 1.15; }
      html[lang="ja"] h1 { font-size: 40px; }
      html[lang="ru"] h1 { font-size: 44px; }
      h1 span { white-space: normal; text-wrap: balance; }
      .big-logo { width: 240px; height: 240px; }
    `,
  },
  nav: [
    'features',
    'docs',
    { label: benchmarksLabel, href: 'benchmarks/' },
    {
      label: {
        en: 'Demo',
        zh: '演示',
        'zh-tw': '示範',
        ja: 'デモ',
        ko: '데모',
        es: 'Demo',
        fr: 'Démo',
        de: 'Demo',
        pt: 'Demo',
        ru: 'Демо',
        it: 'Demo',
        vi: 'Demo',
        id: 'Demo',
        tr: 'Demo',
      },
      href: gallery,
    },
    'community',
    'feedback',
    'sponsors',
  ],
  community: [
    {
      label: localizedCommunity('navLabel'),
      note: localizedCommunity('navNote'),
      href: 'community/',
      icon: 'open-book',
    },
    {
      label: {
        en: 'Telegram group',
        zh: 'Telegram 群组',
        'zh-tw': 'Telegram 群組',
        ja: 'Telegram グループ',
        ko: 'Telegram 그룹',
        es: 'Grupo de Telegram',
        fr: 'Groupe Telegram',
        de: 'Telegram-Gruppe',
        pt: 'Grupo no Telegram',
        ru: 'Группа в Telegram',
        it: 'Gruppo Telegram',
        vi: 'Nhóm Telegram',
        id: 'Grup Telegram',
        tr: 'Telegram grubu',
      },
      note: '@nsgo_dev',
      href: 'https://t.me/nsgo_dev',
      icon: 'telegram',
    },
    {
      label: 'Awesome NSGo',
      note: {
        en: 'Apps, libraries and resources',
        zh: '应用、库和资源',
        'zh-tw': '應用、函式庫與資源',
        ja: 'アプリ・ライブラリ・リソース',
        ko: '앱, 라이브러리 및 리소스',
        es: 'Apps, bibliotecas y recursos',
        fr: 'Apps, bibliothèques et ressources',
        de: 'Apps, Bibliotheken und Ressourcen',
        pt: 'Apps, bibliotecas e recursos',
        ru: 'Приложения, библиотеки и ресурсы',
        it: 'App, librerie e risorse',
        vi: 'Ứng dụng, thư viện và tài nguyên',
        id: 'Aplikasi, pustaka, dan sumber daya',
        tr: 'Uygulamalar, kütüphaneler ve kaynaklar',
      },
      href: 'https://awesomensgo.dev/',
      icon: 'star',
    },
  ],
  accounts: [
    { label: 'ONEO', note: '@oneo666', href: 'https://x.com/oneo666', icon: 'x.com', avatar: './src/assets/sponsors/oneo-me.jpg' },
    { label: '小莫', note: '@suzukaze_haduki', href: 'https://x.com/suzukaze_haduki', icon: 'x.com', avatar: './src/assets/sponsors/houko.png' },
  ],
  docs: {
    sidebar: [
      ...pages.map((page) => page.slug),
      ...groups.map((group) => ({ label: group.label, items: group.pages.map((page) => page.slug) })),
    ],
  },
  sponsors: {
    maintainers: [
      {
        name: 'ONEO',
        login: 'oneo-me',
        avatar: './src/assets/sponsors/oneo-me.jpg',
        text: {
          en: 'Founder, building NSGo since its first line of code',
          zh: '创始人，从第一行代码开始打造 NSGo',
          'zh-tw': '創辦人，從第一行程式碼開始打造 NSGo',
          ja: '創設者。最初の 1 行から NSGo を構築',
          ko: '창립자, 첫 줄의 코드부터 NSGo를 구축',
          es: 'Fundador, construyendo NSGo desde su primera línea de código',
          fr: 'Fondateur, construit NSGo depuis sa première ligne de code',
          de: 'Gründer, entwickelt NSGo seit der ersten Zeile Code',
          pt: 'Fundador, construindo o NSGo desde sua primeira linha de código',
          ru: 'Основатель, развивает NSGo с самой первой строчки кода',
          it: 'Fondatore, sviluppa NSGo dalla prima riga di codice',
          vi: 'Nhà sáng lập, xây dựng NSGo từ dòng mã đầu tiên',
          id: 'Pendiri, membangun NSGo sejak baris kode pertama',
          tr: 'Kurucu, ilk kod satırından beri NSGo’yu geliştiriyor',
        },
      },
      {
        name: '小莫',
        login: 'houko',
        avatar: './src/assets/sponsors/houko.png',
        text: {
          en: 'Core driver, taking NSGo into its fastest growth',
          zh: '核心推动者，带 NSGo 进入高速发展',
          'zh-tw': '核心推動者，帶領 NSGo 邁入高速成長',
          ja: 'コア推進役。NSGo の急成長を牽引',
          ko: '핵심 추진자, NSGo의 가장 빠른 성장을 견인',
          es: 'Impulsor principal, llevando a NSGo a su mayor crecimiento',
          fr: 'Moteur principal, portant NSGo dans sa plus forte croissance',
          de: 'Kerntreiber, führt NSGo in sein schnellstes Wachstum',
          pt: 'Impulsionador principal, levando o NSGo ao seu maior crescimento',
          ru: 'Ключевой контрибьютор, выводящий NSGo на новый темп роста',
          it: 'Motore principale, guida NSGo nella sua crescita più rapida',
          vi: 'Động lực cốt lõi, đưa NSGo vào giai đoạn phát triển nhanh nhất',
          id: 'Penggerak utama, membawa NSGo ke pertumbuhan tercepatnya',
          tr: 'Çekirdek öncü, NSGo’yu en hızlı büyüme dönemine taşıyor',
        },
      },
    ],
    tiers: [],
  },
  footer: {
    copyright: '© 2026 NSGO',
    license: { label: 'Apache-2.0', href: `${repo}/blob/main/LICENSE` },
    links: [
      {
        label: {
          en: 'Docs',
          zh: '文档',
          'zh-tw': '文件',
          ja: 'ドキュメント',
          ko: '문서',
          es: 'Documentación',
          fr: 'Docs',
          de: 'Doku',
          pt: 'Docs',
          ru: 'Документация',
          it: 'Documentazione',
          vi: 'Tài liệu',
          id: 'Dokumentasi',
          tr: 'Belgeler',
        },
        href: 'docs/',
      },
      { label: benchmarksLabel, href: 'benchmarks/' },
      { label: localizedCommunity('title'), href: 'community/' },
      {
        label: {
          en: 'Changelog',
          zh: '更新日志',
          'zh-tw': '更新紀錄',
          ja: '変更履歴',
          ko: '변경 이력',
          es: 'Cambios',
          fr: 'Nouveautés',
          de: 'Änderungen',
          pt: 'Novidades',
          ru: 'Изменения',
          it: 'Modifiche',
          vi: 'Thay đổi',
          id: 'Perubahan',
          tr: 'Değişiklikler',
        },
        href: 'community/?category=release',
      },
      { label: 'GitHub', href: repo },
    ],
  },
  // The icons of the workflow's steps, which its component draws.
  icons: ['folder-plus', 'play', 'test-tube', 'package-check'],
  customCss: ['./src/styles/site.css'],
  // These replace nsgo-website's own route middleware, so its share cards come first; src/seo.ts adds the pages' structured data.
  starlight: { routeMiddleware: ['nsgo-website/share', './src/seo.ts'] },
  home: {
    status: {
      en: `${version} · Open source`,
      zh: `${version} · 开源`,
      'zh-tw': `${version} · 開源`,
      ja: `${version} · オープンソース`,
      ko: `${version} · 오픈소스`,
      es: `${version} · Código abierto`,
      fr: `${version} · Open source`,
      de: `${version} · Open Source`,
      pt: `${version} · Código aberto`,
      ru: `${version} · Открытый код`,
      it: `${version} · Open source`,
      vi: `${version} · Mã nguồn mở`,
      id: `${version} · Sumber terbuka`,
      tr: `${version} · Açık kaynak`,
    },
    headline: {
      en: ['Write it once in Go.', 'Native on every platform.'],
      zh: ['用 Go 写一次，', '在每个平台原生运行'],
      'zh-tw': ['用 Go 寫一次，', '在每個平台原生執行'],
      ja: ['Go で一度書いて、', '全プラットフォームでネイティブに。'],
      ko: ['Go로 한 번 작성하고,', '모든 플랫폼에서 네이티브로.'],
      es: ['Escríbelo una vez en Go.', 'Nativo en cada plataforma.'],
      fr: ['Écrivez une fois en Go.', 'Natif sur chaque plateforme.'],
      de: ['Einmal in Go schreiben.', 'Nativ auf jeder Plattform.'],
      pt: ['Escreva uma vez em Go.', 'Nativo em toda plataforma.'],
      ru: ['Напишите один раз на Go.', 'Нативно на каждой платформе.'],
      it: ['Scrivi una volta in Go.', 'Nativo su ogni piattaforma.'],
      vi: ['Viết một lần bằng Go.', 'Nguyên bản trên mọi nền tảng.'],
      id: ['Tulis sekali dengan Go.', 'Native di setiap platform.'],
      tr: ['Go ile bir kez yazın.', 'Her platformda yerel çalışsın.'],
    },
    lead: {
      en: `NSGo is a cross-platform UI framework. Your app’s state, layout and styles run in Go, and ${platformCount} platforms draw it with their own native views.`,
      zh: `NSGo 是一个跨平台 UI 框架。应用的状态、布局和样式在 Go 中运行，再由 ${platformCount} 个平台用各自的原生视图绘制。`,
      'zh-tw': `NSGo 是一個跨平台 UI 框架。應用的狀態、版面與樣式執行於 Go 中，並由 ${platformCount} 個平台以各自的原生視圖繪製。`,
      ja: `NSGo はクロスプラットフォーム UI フレームワークです。アプリの状態・レイアウト・スタイルは Go で動作し、${platformCount} のプラットフォームがそれぞれのネイティブビューで描画します。`,
      ko: `NSGo는 크로스 플랫폼 UI 프레임워크입니다. 앱의 상태, 레이아웃, 스타일은 Go에서 실행되고 ${platformCount}개 플랫폼이 각자의 네이티브 뷰로 그립니다.`,
      es: `NSGo es un framework de UI multiplataforma. El estado, el diseño y los estilos de tu app corren en Go, y ${platformCount} plataformas la dibujan con sus propias vistas nativas.`,
      fr: `NSGo est un framework d’interface multiplateforme. L’état, la mise en page et les styles de votre app tournent en Go, et ${platformCount} plateformes la dessinent avec leurs propres vues natives.`,
      de: `NSGo ist ein plattformübergreifendes UI-Framework. Zustand, Layout und Styles deiner App laufen in Go, und ${platformCount} Plattformen zeichnen sie mit ihren eigenen nativen Views.`,
      pt: `NSGo é um framework de UI multiplataforma. O estado, o layout e os estilos do seu app rodam em Go, e ${platformCount} plataformas o desenham com suas próprias views nativas.`,
      ru: `NSGo — кроссплатформенный UI-фреймворк. Состояние, раскладка и стили приложения работают на Go, а ${platformCount} платформ отрисовывают его собственными нативными компонентами.`,
      it: `NSGo è un framework UI multipiattaforma. Stato, layout e stili della tua app girano in Go e ${platformCount} piattaforme la disegnano con le proprie viste native.`,
      vi: `NSGo là framework giao diện đa nền tảng. Trạng thái, bố cục và kiểu dáng ứng dụng chạy bằng Go, còn ${platformCount} nền tảng tự vẽ bằng giao diện gốc của riêng mình.`,
      id: `NSGo adalah framework UI lintas platform. State, tata letak, dan gaya aplikasi berjalan di Go, dan ${platformCount} platform menggambarnya dengan tampilan native masing-masing.`,
      tr: `NSGo çapraz platform bir UI çerçevesidir. Uygulamanızın durumu, düzeni ve stilleri Go’da çalışır; ${platformCount} platform onu kendi yerel görünümleriyle çizer.`,
    },
    actions: [
      {
        label: {
          en: 'Build your first app',
          zh: '开始写第一个应用',
          'zh-tw': '打造你的第一個應用',
          ja: '最初のアプリを作る',
          ko: '첫 앱 만들기',
          es: 'Crea tu primera app',
          fr: 'Créer votre première app',
          de: 'Erste App erstellen',
          pt: 'Crie seu primeiro app',
          ru: 'Создайте первое приложение',
          it: 'Crea la tua prima app',
          vi: 'Tạo ứng dụng đầu tiên',
          id: 'Buat aplikasi pertama Anda',
          tr: 'İlk uygulamanızı oluşturun',
        },
        href: 'docs/getting-started/',
      },
      {
        label: {
          en: 'Try the live demo',
          zh: '在线体验',
          'zh-tw': '線上體驗',
          ja: 'ライブデモを試す',
          ko: '라이브 데모 체험',
          es: 'Probar demo en vivo',
          fr: 'Essayer la démo',
          de: 'Live-Demo testen',
          pt: 'Testar demo ao vivo',
          ru: 'Открыть демо',
          it: 'Prova la demo dal vivo',
          vi: 'Thử bản demo trực tiếp',
          id: 'Coba demo langsung',
          tr: 'Canlı demoyu deneyin',
        },
        href: gallery,
      },
    ],
    visual: './src/components/home/Platforms.astro',
    sections: buildHomeSections(repo, gallery, goApp),
  },
});
