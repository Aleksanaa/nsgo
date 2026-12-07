import { SITE_LANGS, asSiteLang, type SiteLang } from '../locales';

export const COMMUNITY_CATEGORIES = ['article', 'update', 'release'] as const;
export type CommunityCategory = (typeof COMMUNITY_CATEGORIES)[number];

export interface CommunityPostData {
  title: string;
  description: string;
  date: Date;
  category: CommunityCategory;
  author: string;
  authorUrl?: string;
  tags: string[];
  version?: string;
  draft: boolean;
}

export interface CommunityEntryLike {
  id: string;
  body?: string;
  filePath?: string;
  data: CommunityPostData;
}

export interface ResolvedCommunityPost<T extends CommunityEntryLike = CommunityEntryLike> {
  /** Post path below its language folder, e.g. "nsgo-0-5-0". */
  slug: string;
  /** The page language being rendered. */
  lang: SiteLang;
  /** The language of the underlying Markdown file. */
  sourceLang: SiteLang;
  /** True when the requested language lacks a translation and fell back. */
  isFallback: boolean;
  /** All languages that have a published copy of this post. */
  availableLangs: SiteLang[];
  /** Relative repository path for "Edit on GitHub". */
  repoPath: string;
  /** Estimated reading time in minutes (at least 1). */
  readingMinutes: number;
  entry: T;
}

const SITE_LANG_SET = new Set<string>(SITE_LANGS);

/** Split a collection entry id ("zh/nsgo-0-5-0") into its language and slug. */
export function parseCommunityId(id: string): { lang: SiteLang; slug: string } | null {
  const normalized = id.replace(/\\/g, '/').replace(/^\/+|\/+$/g, '');
  const slash = normalized.indexOf('/');
  if (slash <= 0) return null;
  const lang = normalized.slice(0, slash);
  const slug = normalized.slice(slash + 1);
  if (!slug || !SITE_LANG_SET.has(lang)) return null;
  return { lang: asSiteLang(lang), slug };
}

/** Public path for the community index or a single post in a language. */
export function communityHref(lang: SiteLang, slug?: string, base = '/'): string {
  const root = base.replace(/\/$/, '');
  const prefix = lang === 'en' ? '' : `/${lang}`;
  const tail = slug ? `${slug.replace(/^\/+|\/+$/g, '')}/` : '';
  return `${root}${prefix}/community/${tail}`;
}

/** Public path for the RSS feed in a language. */
export function communityRssHref(lang: SiteLang, base = '/'): string {
  const root = base.replace(/\/$/, '');
  const prefix = lang === 'en' ? '' : `/${lang}`;
  return `${root}${prefix}/community/rss.xml`;
}

/** Estimate reading time in minutes, handling both CJK characters and Latin words. */
export function estimateReadingMinutes(markdown: string): number {
  const plain = markdown
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/`[^`]*`/g, ' ')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/<[^>]+>/g, ' ');
  const cjkCount = (plain.match(/[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Hangul}]/gu) ?? []).length;
  const latinWords = plain
    .replace(/[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Hangul}]/gu, ' ')
    .trim()
    .split(/\s+/)
    .filter(Boolean).length;
  const minutes = cjkCount / 360 + latinWords / 220;
  return Math.max(1, Math.round(minutes));
}

function repoPathOf(entry: CommunityEntryLike, sourceLang: SiteLang, slug: string): string {
  if (entry.filePath) {
    const normalized = entry.filePath.replace(/\\/g, '/');
    const idx = normalized.indexOf('docs/community/');
    if (idx >= 0) return normalized.slice(idx);
  }
  return `docs/community/${sourceLang}/${slug}.md`;
}

/**
 * Resolve every non-draft community post for `lang`, falling back to `en` (or
 * the first available language if no English version exists), sorted newest first.
 */
export function resolveCommunityPosts<T extends CommunityEntryLike>(
  entries: readonly T[],
  lang: SiteLang,
): ResolvedCommunityPost<T>[] {
  const bySlug = new Map<string, Map<SiteLang, T>>();

  for (const entry of entries) {
    if (entry.data.draft) continue;
    const parsed = parseCommunityId(entry.id);
    if (!parsed) continue;
    let translations = bySlug.get(parsed.slug);
    if (!translations) {
      translations = new Map();
      bySlug.set(parsed.slug, translations);
    }
    translations.set(parsed.lang, entry);
  }

  const posts: ResolvedCommunityPost<T>[] = [];
  for (const [slug, translations] of bySlug) {
    const availableLangs = SITE_LANGS.filter((l) => translations.has(l));
    const sourceLang = translations.has(lang)
      ? lang
      : translations.has('en')
        ? 'en'
        : availableLangs[0];
    const entry = translations.get(sourceLang)!;
    posts.push({
      slug,
      lang,
      sourceLang,
      isFallback: sourceLang !== lang,
      availableLangs,
      repoPath: repoPathOf(entry, sourceLang, slug),
      readingMinutes: estimateReadingMinutes(entry.body ?? ''),
      entry,
    });
  }

  return posts.sort(
    (a, b) => b.entry.data.date.getTime() - a.entry.data.date.getTime() || a.slug.localeCompare(b.slug),
  );
}

/** Count posts per category, including total under `all`. */
export function countCategories(
  posts: readonly ResolvedCommunityPost[],
): Record<'all' | CommunityCategory, number> {
  const counts: Record<'all' | CommunityCategory, number> = {
    all: posts.length,
    article: 0,
    update: 0,
    release: 0,
  };
  for (const post of posts) counts[post.entry.data.category] += 1;
  return counts;
}

export function escapeXml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

export interface RssFeedOptions {
  site: string;
  base?: string;
  lang: SiteLang;
  languageTag: string;
  title: string;
  description: string;
  categoryLabel: (category: CommunityCategory) => string;
  posts: readonly ResolvedCommunityPost[];
}

/** Render an RSS 2.0 feed for the community posts in one language. */
export function buildCommunityRss(options: RssFeedOptions): string {
  const origin = options.site.replace(/\/$/, '');
  const base = options.base ?? '/';
  const channelLink = `${origin}${communityHref(options.lang, undefined, base)}`;
  const selfLink = `${origin}${communityRssHref(options.lang, base)}`;
  const lastBuildDate = (options.posts[0]?.entry.data.date ?? new Date()).toUTCString();

  const items = options.posts
    .map((post) => {
      const link = `${origin}${communityHref(options.lang, post.slug, base)}`;
      const { title, description, date, category, tags } = post.entry.data;
      const categories = [options.categoryLabel(category), ...tags]
        .map((c) => `      <category>${escapeXml(c)}</category>`)
        .join('\n');
      return [
        '    <item>',
        `      <title>${escapeXml(title)}</title>`,
        `      <link>${escapeXml(link)}</link>`,
        `      <guid isPermaLink="true">${escapeXml(link)}</guid>`,
        `      <pubDate>${date.toUTCString()}</pubDate>`,
        `      <description>${escapeXml(description)}</description>`,
        categories,
        '    </item>',
      ]
        .filter(Boolean)
        .join('\n');
    })
    .join('\n');

  return [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">',
    '  <channel>',
    `    <title>${escapeXml(options.title)}</title>`,
    `    <link>${escapeXml(channelLink)}</link>`,
    `    <description>${escapeXml(options.description)}</description>`,
    `    <language>${escapeXml(options.languageTag)}</language>`,
    `    <lastBuildDate>${lastBuildDate}</lastBuildDate>`,
    `    <atom:link href="${escapeXml(selfLink)}" rel="self" type="application/rss+xml" />`,
    items,
    '  </channel>',
    '</rss>',
    '',
  ]
    .filter((line) => line !== '')
    .join('\n')
    .concat('\n');
}
