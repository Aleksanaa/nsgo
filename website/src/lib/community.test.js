import { describe, expect, test } from 'bun:test';
import { pathToFileURL } from 'node:url';
import {
  buildCommunityRss,
  communityHref,
  communityRssHref,
  countCategories,
  estimateReadingMinutes,
  parseCommunityId,
  resolveCommunityPosts,
} from './community-core';
import { docLinks } from './doc-links.mjs';

function makeEntry(id, overrides = {}, body = 'Hello world from NSGo community.') {
  return {
    id,
    body,
    data: {
      title: `Title for ${id}`,
      description: `Description for ${id}`,
      date: new Date('2026-12-04T00:00:00Z'),
      category: 'article',
      author: 'NSGo Team',
      tags: [],
      draft: false,
      ...overrides,
    },
  };
}

describe('parseCommunityId', () => {
  test('parses valid language prefixes and nested slugs', () => {
    expect(parseCommunityId('en/nsgo-0-5-0')).toEqual({ lang: 'en', slug: 'nsgo-0-5-0' });
    expect(parseCommunityId('zh-tw/2026/recap')).toEqual({ lang: 'zh-tw', slug: '2026/recap' });
  });

  test('rejects unknown languages or missing slugs', () => {
    expect(parseCommunityId('unknown/post')).toBeNull();
    expect(parseCommunityId('en')).toBeNull();
    expect(parseCommunityId('README')).toBeNull();
  });
});

describe('resolveCommunityPosts', () => {
  const entries = [
    makeEntry('en/nsgo-0-5-0', { date: new Date('2026-12-04T00:00:00Z'), category: 'release', version: 'v0.5.0' }),
    makeEntry('zh/nsgo-0-5-0', {
      title: 'NSGo 0.5.0 发布',
      date: new Date('2026-12-04T00:00:00Z'),
      category: 'release',
      version: 'v0.5.0',
    }),
    makeEntry('en/welcome', { date: new Date('2026-12-07T00:00:00Z'), category: 'update' }),
    makeEntry('zh/zh-only-note', { date: new Date('2026-12-01T00:00:00Z'), category: 'article' }),
    makeEntry('en/secret-draft', { date: new Date('2026-12-08T00:00:00Z'), draft: true }),
  ];

  test('filters drafts, sorts newest first, and resolves translations with fallback', () => {
    const zhPosts = resolveCommunityPosts(entries, 'zh');
    expect(zhPosts.map((p) => p.slug)).toEqual(['welcome', 'nsgo-0-5-0', 'zh-only-note']);

    expect(zhPosts[0].sourceLang).toBe('en');
    expect(zhPosts[0].isFallback).toBe(true);
    expect(zhPosts[0].repoPath).toBe('docs/community/en/welcome.md');

    expect(zhPosts[1].sourceLang).toBe('zh');
    expect(zhPosts[1].isFallback).toBe(false);
    expect(zhPosts[1].availableLangs).toEqual(['en', 'zh']);

    const jaPosts = resolveCommunityPosts(entries, 'ja');
    const zhOnly = jaPosts.find((p) => p.slug === 'zh-only-note');
    expect(zhOnly.sourceLang).toBe('zh');
    expect(zhOnly.isFallback).toBe(true);
  });

  test('counts categories accurately', () => {
    const counts = countCategories(resolveCommunityPosts(entries, 'en'));
    expect(counts).toEqual({ all: 3, article: 1, update: 1, release: 1 });
  });
});

describe('estimateReadingMinutes', () => {
  test('estimates English and CJK reading time and ignores fenced code', () => {
    expect(estimateReadingMinutes('short text')).toBe(1);
    const english = Array.from({ length: 660 }, () => 'word').join(' ');
    expect(estimateReadingMinutes(english)).toBe(3);
    const chinese = '跨平台原生框架'.repeat(120);
    expect(estimateReadingMinutes(chinese)).toBe(2);
  });
});

describe('URLs and RSS feed', () => {
  test('builds localized community and RSS paths', () => {
    expect(communityHref('en')).toBe('/community/');
    expect(communityHref('en', 'nsgo-0-5-0')).toBe('/community/nsgo-0-5-0/');
    expect(communityHref('zh', 'nsgo-0-5-0')).toBe('/zh/community/nsgo-0-5-0/');
    expect(communityRssHref('en')).toBe('/community/rss.xml');
    expect(communityRssHref('zh')).toBe('/zh/community/rss.xml');
  });

  test('generates escaped RSS 2.0 XML', () => {
    const posts = resolveCommunityPosts(
      [
        makeEntry('en/a-b', {
          title: 'A & B <Release>',
          description: 'Uses "quotes" & tags',
          date: new Date('2026-12-07T00:00:00Z'),
          category: 'release',
          tags: ['go', 'ui'],
        }),
      ],
      'en',
    );
    const xml = buildCommunityRss({
      site: 'https://nsgo.dev',
      lang: 'en',
      languageTag: 'en-US',
      title: 'NSGo Community',
      description: 'Community updates',
      categoryLabel: (c) => c,
      posts,
    });
    expect(xml).toContain('<title>A &amp; B &lt;Release&gt;</title>');
    expect(xml).toContain('<description>Uses &quot;quotes&quot; &amp; tags</description>');
    expect(xml).toContain('<link>https://nsgo.dev/community/a-b/</link>');
    expect(xml).toContain('href="https://nsgo.dev/community/rss.xml" rel="self"');
    expect(xml).toContain('<category>release</category>');
    expect(xml).toContain('<category>go</category>');
  });
});

describe('docLinks for community posts', () => {
  test('rewrites relative sibling community links and cross-links to docs/public', () => {
    const plugin = docLinks({ base: '/' })({
      fileURL: pathToFileURL('/repo/docs/community/zh/introducing-nsgo-community.md'),
    });
    expect(plugin).not.toBeNull();

    const rewritten = [];
    const ctx = { setProperty: (_node, _key, value) => rewritten.push(value) };

    plugin.link({ url: 'nsgo-0-5-0.md#highlights' }, ctx);
    plugin.link({ url: '../../public/zh/getting-started.md' }, ctx);
    plugin.link({ url: 'https://github.com/nsgo-dev/nsgo' }, ctx);

    expect(rewritten).toEqual(['/zh/community/nsgo-0-5-0/#highlights', '/zh/docs/getting-started/']);
  });
});
