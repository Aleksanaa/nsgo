import type { APIRoute, GetStaticPaths } from 'astro';
import { DATE_LOCALES, NON_DEFAULT_LANGS, asSiteLang } from '../../../locales';
import { getCommunityPosts } from '../../../lib/community';
import { buildCommunityRss } from '../../../lib/community-core';
import { communityCopies } from '../../../lib/community-copy';

export const getStaticPaths: GetStaticPaths = () =>
  NON_DEFAULT_LANGS.map((lang) => ({ params: { lang } }));

export const GET: APIRoute = async ({ params, site }) => {
  const lang = asSiteLang(params.lang ?? 'en');
  const copy = communityCopies[lang];
  const posts = await getCommunityPosts(lang);
  const xml = buildCommunityRss({
    site: site?.href ?? 'https://nsgo.dev',
    base: import.meta.env.BASE_URL,
    lang,
    languageTag: DATE_LOCALES[lang],
    title: `NSGo ${copy.title}`,
    description: copy.description,
    categoryLabel: (c) => copy.categories[c],
    posts,
  });
  return new Response(xml, { headers: { 'Content-Type': 'application/rss+xml; charset=utf-8' } });
};
