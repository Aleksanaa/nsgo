import type { APIRoute } from 'astro';
import { DATE_LOCALES } from '../../locales';
import { getCommunityPosts } from '../../lib/community';
import { buildCommunityRss } from '../../lib/community-core';
import { communityCopies } from '../../lib/community-copy';

export const GET: APIRoute = async ({ site }) => {
  const copy = communityCopies.en;
  const posts = await getCommunityPosts('en');
  const xml = buildCommunityRss({
    site: site?.href ?? 'https://nsgo.dev',
    base: import.meta.env.BASE_URL,
    lang: 'en',
    languageTag: DATE_LOCALES.en,
    title: `NSGo ${copy.title}`,
    description: copy.description,
    categoryLabel: (c) => copy.categories[c],
    posts,
  });
  return new Response(xml, { headers: { 'Content-Type': 'application/rss+xml; charset=utf-8' } });
};
