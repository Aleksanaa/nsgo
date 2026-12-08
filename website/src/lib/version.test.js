import { describe, expect, test } from 'bun:test';
import { latestVersion, parseStableVersion, pickLatestVersion } from './version.ts';

describe('version', () => {
  test('parses stable semver tags and ignores prereleases', () => {
    expect(parseStableVersion('v0.5.0')).toEqual([0, 5, 0]);
    expect(parseStableVersion('0.5.0')).toEqual([0, 5, 0]);
    expect(parseStableVersion('v0.5.1-nightly.20261207')).toBeNull();
    expect(parseStableVersion('v1.0.0-rc.1')).toBeNull();
    expect(parseStableVersion('not-a-version')).toBeNull();
  });

  test('picks highest stable version across candidates', () => {
    expect(
      pickLatestVersion(['v0.3.4', 'v0.5.1-nightly.20261207', 'v0.4.0', 'v0.5.0', 'v0.10.0', 'v0.2.0']),
    ).toBe('v0.10.0');
    expect(pickLatestVersion(['v0.5.1-nightly.20261207'])).toBeNull();
  });

  test('resolves current repository release version', () => {
    expect(latestVersion()).toMatch(/^v\d+\.\d+\.\d+$/);
  });
});
