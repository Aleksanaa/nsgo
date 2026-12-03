import type { APIRoute } from 'astro';

// Every page may be crawled; the sitemaps are Starlight's, of the site's pages, and the gallery's, which public/ serves outside Astro's routes.
export const GET: APIRoute = ({ site }) => {
  const at = (path: string) => new URL(`${import.meta.env.BASE_URL.replace(/\/$/, '')}/${path}`, site).href;
  const body = ['User-agent: *', 'Allow: /', '', `Sitemap: ${at('sitemap-index.xml')}`, `Sitemap: ${at('sitemap-gallery.xml')}`, ''].join('\n');
  return new Response(body, { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
};
