// The header and the home page link the gallery at its full address, so
// nsgo-website opens it in a new tab (gallery.ts). The dev server
// serves its own build of the gallery, so its pages link that one instead.
import { defineMiddleware } from 'astro:middleware';
import { gallery } from './gallery';

export const onRequest = defineMiddleware(async (_context, next) => {
  const response = await next();
  if (!import.meta.env.DEV || !response.headers.get('content-type')?.includes('text/html')) return response;
  const local = new URL(gallery).pathname;
  const html = (await response.text()).replaceAll(gallery, local);
  return new Response(html, { status: response.status, statusText: response.statusText, headers: response.headers });
});
