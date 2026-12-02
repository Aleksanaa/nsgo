package dev.oneo.nsgo;

import java.util.Arrays;

/**
 * Matches hardware and software key presses against a surface's current keymap,
 * tracking pending prefixes of multi-stroke shortcuts (bindings whose key holds
 * space-separated normalized strokes such as "ctrl+k ctrl+c"). Mirrors
 * Go's internal/driver.KeyMatcher.
 */
final class KeyMatcher {
    static final long SEQUENCE_TIMEOUT_MS = 1500L;
    static final int KEY_USE_TEXT = 8;

    static final class Match {
        static final Match NONE = new Match(0, false);
        static final Match CONSUMED = new Match(0, true);

        final int id;
        final boolean consumed;

        Match(int id, boolean consumed) {
            this.id = id;
            this.consumed = consumed;
        }
    }

    private String[][] strokes = new String[0][];
    private int[] flags = new int[0];
    private int[] ids = new int[0];
    private int[] pending = new int[0];
    private int pendingCount;
    private int depth;
    private long atMs;

    void setKeymap(String[] keys, int[] flags, int[] ids) {
        int n = keys == null ? 0 : keys.length;
        String[][] split = new String[n][];
        for (int i = 0; i < n; i++) {
            String k = keys[i];
            if (k == null || k.isEmpty()) {
                split[i] = new String[0];
            } else if (k.indexOf(' ') >= 0) {
                split[i] = k.split(" ");
            } else {
                split[i] = new String[] {k};
            }
        }
        this.strokes = split;
        this.flags = flags == null ? new int[0] : Arrays.copyOf(flags, n);
        this.ids = ids == null ? new int[0] : Arrays.copyOf(ids, n);
        if (depth == 0) return;
        int kept = 0;
        for (int p = 0; p < pendingCount; p++) {
            int id = pending[p];
            int idx = indexOfId(id);
            if (idx >= 0 && strokes[idx].length > depth) {
                pending[kept++] = id;
            }
        }
        pendingCount = kept;
        if (pendingCount == 0) {
            reset();
        }
    }

    void reset() {
        pendingCount = 0;
        depth = 0;
        atMs = 0;
    }

    boolean isPending(long nowMs) {
        return depth > 0 && (nowMs - atMs) < SEQUENCE_TIMEOUT_MS;
    }

    boolean isEmpty() {
        return ids.length == 0;
    }

    Match match(String[] names, int focus, boolean repeat, long nowMs) {
        if (ids.length == 0 || names == null || names.length == 0 || isBareModifier(names)) {
            return Match.NONE;
        }
        if (depth > 0 && (nowMs - atMs) >= SEQUENCE_TIMEOUT_MS) {
            reset();
        }
        if (depth > 0) {
            if (repeat) {
                return Match.CONSUMED;
            }
            boolean anyEligible = false;
            for (int i = ids.length - 1; i >= 0; i--) {
                if (!hasPending(ids[i]) || !firesOver(flags[i], focus)) continue;
                anyEligible = true;
                String[] s = strokes[i];
                if (s.length <= depth || !contains(names, s[depth])) continue;
                if (s.length == depth + 1) {
                    int id = ids[i];
                    reset();
                    return new Match(id, true);
                }
                int[] next = new int[pendingCount];
                int nextCount = 0;
                for (int j = 0; j < ids.length; j++) {
                    if (!hasPending(ids[j]) || !firesOver(flags[j], focus)) continue;
                    String[] cs = strokes[j];
                    if (cs.length > depth + 1 && contains(names, cs[depth])) {
                        if (nextCount == next.length) next = Arrays.copyOf(next, Math.max(4, next.length * 2));
                        next[nextCount++] = ids[j];
                    }
                }
                pending = next;
                pendingCount = nextCount;
                depth++;
                atMs = nowMs;
                return Match.CONSUMED;
            }
            reset();
            if (anyEligible) {
                return Match.CONSUMED;
            }
        }
        for (int i = ids.length - 1; i >= 0; i--) {
            String[] s = strokes[i];
            if (s.length == 0 || !contains(names, s[0]) || !firesOver(flags[i], focus)) continue;
            if (s.length == 1) {
                if (repeat && (flags[i] & 2) == 0) {
                    return Match.CONSUMED;
                }
                return new Match(ids[i], true);
            }
            if (repeat) {
                return Match.CONSUMED;
            }
            pendingCount = 0;
            for (int j = 0; j < ids.length; j++) {
                String[] cs = strokes[j];
                if (cs.length > 1 && contains(names, cs[0]) && firesOver(flags[j], focus)) {
                    if (pendingCount == pending.length) {
                        pending = Arrays.copyOf(pending, Math.max(4, pending.length * 2));
                    }
                    pending[pendingCount++] = ids[j];
                }
            }
            depth = 1;
            atMs = nowMs;
            return Match.CONSUMED;
        }
        return Match.NONE;
    }

    private int indexOfId(int id) {
        for (int i = 0; i < ids.length; i++) {
            if (ids[i] == id) return i;
        }
        return -1;
    }

    private boolean hasPending(int id) {
        for (int i = 0; i < pendingCount; i++) {
            if (pending[i] == id) return true;
        }
        return false;
    }

    private static boolean firesOver(int bindingFlags, int focus) {
        if ((focus & KEY_USE_TEXT) != 0 && (bindingFlags & 1) == 0) return false;
        return (focus & (bindingFlags >> 2)) == 0;
    }

    private static boolean contains(String[] names, String target) {
        for (String n : names) {
            if (target.equals(n)) return true;
        }
        return false;
    }

    private static boolean isBareModifier(String[] names) {
        for (String n : names) {
            if (!"shift".equals(n) && !"ctrl".equals(n) && !"alt".equals(n) && !"meta".equals(n) && !"mod".equals(n)) {
                return false;
            }
        }
        return true;
    }
}
