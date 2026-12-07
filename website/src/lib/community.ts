import { getCollection, type CollectionEntry } from 'astro:content';
import type { SiteLang } from '../locales';
import {
  resolveCommunityPosts,
  type ResolvedCommunityPost,
} from './community-core';

export type CommunityEntry = CollectionEntry<'community'>;
export type CommunityPost = ResolvedCommunityPost<CommunityEntry>;

/** All published community posts for `lang`, with English fallback when untranslated. */
export async function getCommunityPosts(lang: SiteLang): Promise<CommunityPost[]> {
  const entries = await getCollection('community');
  return resolveCommunityPosts(entries, lang);
}
