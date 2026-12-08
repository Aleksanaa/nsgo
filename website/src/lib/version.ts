import { execFileSync } from 'node:child_process';
import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const SEMVER_RE = /^v?(\d+)\.(\d+)\.(\d+)$/;

/** Parse a stable release tag like "v0.5.0" or "0.5.0" into [major, minor, patch]. */
export function parseStableVersion(raw: string): [number, number, number] | null {
  const m = SEMVER_RE.exec(raw.trim());
  if (!m) return null;
  return [Number(m[1]), Number(m[2]), Number(m[3])];
}

export function compareVersions(a: [number, number, number], b: [number, number, number]): number {
  for (let i = 0; i < 3; i++) {
    if (a[i] !== b[i]) return a[i] - b[i];
  }
  return 0;
}

/** Pick the highest stable semver from a list of candidate strings, formatted with a leading "v". */
export function pickLatestVersion(candidates: Iterable<string>): string | null {
  let best: [number, number, number] | null = null;
  for (const raw of candidates) {
    const parsed = parseStableVersion(raw);
    if (!parsed) continue;
    if (!best || compareVersions(parsed, best) > 0) best = parsed;
  }
  return best ? `v${best.join('.')}` : null;
}

function versionsFromCommunity(): string[] {
  const dir = fileURLToPath(new URL('../../../docs/community/en/', import.meta.url));
  const versions: string[] = [];
  try {
    for (const entry of readdirSync(dir)) {
      if (!entry.endsWith('.md') && !entry.endsWith('.mdx')) continue;
      const head = readFileSync(`${dir}/${entry}`, 'utf8').slice(0, 1024);
      const fm = /^---\n([\s\S]*?)\n---/.exec(head);
      if (!fm) continue;
      const match = /^version:\s*['"]?([^\s'"]+)['"]?/m.exec(fm[1]);
      if (match) versions.push(match[1]);
    }
  } catch {
    // Directory missing in unusual environments; fall through to git tags.
  }
  return versions;
}

function versionsFromGitTags(): string[] {
  try {
    const out = execFileSync('git', ['tag', '--list', 'v*'], {
      cwd: fileURLToPath(new URL('../../../', import.meta.url)),
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
    });
    return out.split(/\r?\n/).filter(Boolean);
  } catch {
    return [];
  }
}

/**
 * Resolve the latest stable NSGo release version (e.g. "v0.5.0").
 * Reads both docs/community/en release posts (always present in shallow CI
 * checkouts) and local git tags, ignoring prerelease/nightly tags.
 */
export function latestVersion(): string {
  return pickLatestVersion([...versionsFromCommunity(), ...versionsFromGitTags()]) ?? 'v0.5.0';
}
