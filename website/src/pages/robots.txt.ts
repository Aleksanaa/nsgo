import type { APIRoute } from 'astro';

// Every page may be crawled; sitemap.xml names the site's pages and the gallery's, and sitemap-index.xml is Starlight's own, which the pages' heads link.
export const GET: APIRoute = ({ site }) => {
  const at = (path: string) => new URL(`${import.meta.env.BASE_URL.replace(/\/$/, '')}/${path}`, site).href;
  const body = ['User-agent: *', 'Allow: /', '', `Sitemap: ${at('sitemap.xml')}`, `Sitemap: ${at('sitemap-index.xml')}`, ''].join('\n');
  return new Response(body, { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
};
