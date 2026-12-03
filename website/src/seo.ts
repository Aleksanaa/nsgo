// Structured data for search engines, as JSON-LD in each page's head: the home pages describe the site and NSGo itself, and the docs pages are articles of that site. nsgo-website's share middleware, which runs first, sets the title, description and card these repeat.
import { defineRouteMiddleware } from '@astrojs/starlight/route-data';
import { langOf, site } from 'nsgo-website/site';

type Head = App.Locals['starlightRoute']['head'];

const repo = 'https://github.com/nsgo-dev/nsgo';

export const onRequest = defineRouteMiddleware((context) => {
  const route = context.locals.starlightRoute;
  if (route.entry.id === '404' || !context.site) return;
  const s = site[langOf(route.lang)];
  const page = new URL(context.url.pathname, context.site).href;
  const root = new URL(import.meta.env.BASE_URL, context.site).href;
  const image = route.head.find((h) => h.tag === 'meta' && h.attrs?.property === 'og:image')?.attrs?.content;
  const description = route.entry.data.description ?? s.description;
  const website = { '@type': 'WebSite', '@id': `${root}#website`, name: s.name, url: root };

  let data: object | undefined;
  if (route.entry.data.title === s.title) {
    data = {
      '@context': 'https://schema.org',
      '@graph': [
        { ...website, description, inLanguage: route.lang },
        {
          '@type': 'SoftwareSourceCode',
          name: s.name,
          description,
          url: root,
          codeRepository: repo,
          programmingLanguage: ['Go', 'TypeScript'],
          license: 'https://www.apache.org/licenses/LICENSE-2.0',
          ...(image ? { image } : {}),
        },
      ],
    };
  } else if (/(^|\/)docs(\/|$)/.test(route.id)) {
    data = {
      '@context': 'https://schema.org',
      '@type': 'TechArticle',
      headline: route.entry.data.title,
      description,
      url: page,
      inLanguage: route.lang,
      isPartOf: website,
      ...(image ? { image } : {}),
    };
  }
  if (!data) return;
  route.head.push({ tag: 'script', attrs: { type: 'application/ld+json' }, content: JSON.stringify(data) } as Head[number]);
});
