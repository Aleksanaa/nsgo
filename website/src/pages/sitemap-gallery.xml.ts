import type { APIRoute } from 'astro';
import { gallery } from '../gallery';

// The gallery is built into public/gallery/ (scripts/build-gallery.mjs), so Starlight's sitemap does not list it; robots.txt names this one beside it.
export const GET: APIRoute = () => {
  const body = `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>${gallery}</loc></url></urlset>\n`;
  return new Response(body, { headers: { 'Content-Type': 'application/xml; charset=utf-8' } });
};
