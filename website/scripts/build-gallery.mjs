// Builds the gallery for the web and puts it in public/gallery/ for the
// site's demo links at /gallery/: the tool's site, its wasm compressed
// (web-build.mjs), behind gallery-loader.html, which reports its download,
// decompression, compilation and start progress and is written to
// app.html. index.html is gallery-frame.html, which runs app.html in a
// frame drawn as the platform the visitor chooses. loader.html, the
// gallery's old address, redirects to /gallery/.
//
// public/gallery/ is generated: do not edit it.
import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { buildWeb, website } from './web-build.mjs';
import { gallery } from '../src/gallery.ts';

const galleryDir = path.join(website, 'public', 'gallery');

// emitModule copies a loader module into the gallery under its content
// hash. A cached app.html then never pairs with a newer module.
function emitModule(name) {
  const source = readFileSync(path.join(website, 'scripts', name), 'utf8');
  const hash = createHash('sha256').update(source).digest('hex').slice(0, 10);
  const file = name.replace(/\.js$/, `-${hash}.js`);
  mkdirSync(galleryDir, { recursive: true });
  writeFileSync(path.join(galleryDir, file), source);
  return `./${file}`;
}

rmSync(galleryDir, { recursive: true, force: true });

console.log('Building the gallery for the web...');
const app = buildWeb({ app: 'examples/gallery', name: 'Gallery', output: galleryDir });
const icon =
  readFileSync(path.join(galleryDir, 'index.html'), 'utf8').match(/<link rel="icon" href="([^"]+)">/)?.[1] ?? '';

const downloader = emitModule('gallery-download.js');
const store = emitModule('gallery-store.js');
copyFileSync(fileURLToPath(import.meta.resolve('zstddec')), path.join(galleryDir, 'zstddec.mjs'));

writeFileSync(
  path.join(galleryDir, 'app.html'),
  readFileSync(path.join(website, 'scripts', 'gallery-loader.html'), 'utf8')
    .replaceAll('__EXEC__', app.exec)
    .replaceAll('__STREAM__', app.stream)
    .replaceAll('__RESOURCES__', JSON.stringify(app.resources ?? {}))
    .replaceAll('__STREAM_SIZE__', String(app.streamSize))
    .replaceAll('__WASM_SIZE__', String(app.wasmSize))
    .replaceAll('__DOWNLOAD__', downloader)
    .replaceAll('__STORE__', store)
    .replaceAll('__ICON__', icon)
    .replaceAll('__URL__', gallery),
);
writeFileSync(
  path.join(galleryDir, 'index.html'),
  readFileSync(path.join(website, 'scripts', 'gallery-frame.html'), 'utf8')
    .replaceAll('__ICON__', icon)
    .replaceAll('__URL__', gallery)
    .replaceAll('__IMAGE__', new URL('/share/en.png', gallery).href),
);
writeFileSync(
  path.join(galleryDir, 'loader.html'),
  '<!doctype html><meta charset="utf-8"><meta name="robots" content="noindex"><link rel="canonical" href="./">' +
    '<script>location.replace("./" + location.search + location.hash)</script>\n',
);
