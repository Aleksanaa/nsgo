import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';
import { z } from 'astro/zod';
import { docsCollection } from 'nsgo-website/content';
import { SITE_LANGS } from './locales';

const communityFolders = `{${SITE_LANGS.join(',')}}`;

export const communitySchema = z.object({
  title: z.string(),
  description: z.string(),
  date: z.coerce.date(),
  category: z.enum(['article', 'update', 'release']),
  author: z.string().default('NSGo Team'),
  authorUrl: z.url().optional(),
  tags: z.array(z.string()).default([]),
  version: z.string().optional(),
  draft: z.boolean().default(false),
});

// The docs are docs/public/; the community posts are docs/community/, one
// folder per language code (en/, zh/, ...) with fallback to English.
export const collections = {
  docs: docsCollection(),
  community: defineCollection({
    loader: glob({
      base: '../docs/community',
      pattern: `${communityFolders}/**/[^_]*.{md,mdx}`,
      generateId: ({ entry }) => entry.replace(/\.mdx?$/, '').replace(/\/index$/, ''),
    }),
    schema: communitySchema,
  }),
};
