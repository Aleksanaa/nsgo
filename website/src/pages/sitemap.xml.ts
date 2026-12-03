import type { APIRoute } from 'astro';

// The address crawlers and tools try first. Starlight's sitemap only writes sitemap-index.xml, whose sitemap-0.xml holds every page until @astrojs/sitemap's 45,000-entry limit, and an index may not name another index, so this one names the page sitemap itself beside the gallery's.
export const GET: APIRoute = ({ site }) => {
  const at = (path: string) => new URL(`${import.meta.env.BASE_URL.replace(/\/$/, '')}/${path}`, site).href;
  const entries = ['sitemap-0.xml', 'sitemap-gallery.xml'].map((file) => `<sitemap><loc>${at(file)}</loc></sitemap>`).join('');
  const body = `<?xml version="1.0" encoding="UTF-8"?><sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${entries}</sitemapindex>\n`;
  return new Response(body, { headers: { 'Content-Type': 'application/xml; charset=utf-8' } });
};
