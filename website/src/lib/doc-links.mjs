// Rewrites the relative .md links between docs/public and docs/community pages,
// which work on GitHub, into the site's URLs: `testing.md#run` on a Chinese doc
// becomes /zh/docs/testing/#run, and `nsgo-0-5-0.md` in a community post becomes
// /community/nsgo-0-5-0/. A Sätteri mdast plugin.
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export function docLinks({ base }) {
  return (context) => {
    const file = context.fileURL ? fileURLToPath(context.fileURL) : '';
    const match = file.split(path.sep).join('/').match(/docs\/(public|community)\/([a-z]{2}(?:-[a-z]{2})?)\/(.*)\.md$/);
    if (!match) return null;
    const [, rootKind, lang, id] = match;
    return {
      name: 'nsgo-doc-links',
      link(node, ctx) {
        const href = node.url;
        if (/^[a-z]+:|^\/|^#/i.test(href)) return;
        const [target, hash] = href.split('#');
        if (!target.endsWith('.md')) return;
        const resolved = path.posix.normalize(path.posix.join(rootKind, lang, path.posix.dirname(id), target));
        const dest = resolved.match(/^(public|community)\/([a-z]{2}(?:-[a-z]{2})?)\/(.*)\.md$/);
        if (!dest) return;
        const [, destKind, destLang, destId] = dest;
        const section = destKind === 'public' ? 'docs' : 'community';
        const page = destId === 'index' ? `${section}/` : `${section}/${destId.replace(/\/index$/, '')}/`;
        ctx.setProperty(node, 'url', `${base}${destLang === 'en' ? '' : `${destLang}/`}${page}${hash ? `#${hash}` : ''}`);
      },
    };
  };
}
