package dev.oneo.nsgo;

public final class KeyMatcherCheck {
    private static void check(boolean cond, String msg) {
        if (!cond) throw new AssertionError(msg);
    }

    public static void main(String[] args) {
        KeyMatcher m = new KeyMatcher();
        m.setKeymap(
            new String[] {"ctrl+k", "ctrl+k ctrl+c", "ctrl+k ctrl+u", "ctrl+k ctrl+x ctrl+s", "g g"},
            new int[] {1, 1, 1, 1, 0},
            new int[] {1, 2, 3, 4, 5}
        );

        long t = 1000L;
        // Newer multi-stroke shadows older single-stroke ctrl+k.
        KeyMatcher.Match r = m.match(new String[] {"mod+k", "ctrl+k"}, KeyMatcher.KEY_USE_TEXT, false, t);
        check(r.consumed && r.id == 0 && m.isPending(t), "first stroke should enter pending");

        // Bare modifier does not cancel.
        r = m.match(new String[] {"ctrl"}, KeyMatcher.KEY_USE_TEXT, false, t + 50);
        check(!r.consumed && r.id == 0 && m.isPending(t + 50), "bare modifier should not cancel");

        // Second stroke completes ctrl+k ctrl+c.
        r = m.match(new String[] {"mod+c", "ctrl+c"}, KeyMatcher.KEY_USE_TEXT, false, t + 100);
        check(r.consumed && r.id == 2 && !m.isPending(t + 100), "second stroke should dispatch id 2");

        // Three-stroke sequence refreshes timeout.
        t += 2000;
        r = m.match(new String[] {"ctrl+k"}, 0, false, t);
        check(r.consumed && r.id == 0, "3-stroke #1");
        r = m.match(new String[] {"ctrl+x"}, 0, false, t + 1400);
        check(r.consumed && r.id == 0, "3-stroke #2");
        r = m.match(new String[] {"ctrl+s"}, 0, false, t + 2800);
        check(r.consumed && r.id == 4, "3-stroke #3");

        // Timeout expires pending state.
        t += 5000;
        m.match(new String[] {"ctrl+k"}, 0, false, t);
        check(!m.isPending(t + KeyMatcher.SEQUENCE_TIMEOUT_MS), "should expire at timeout");
        r = m.match(new String[] {"ctrl+c"}, 0, false, t + KeyMatcher.SEQUENCE_TIMEOUT_MS);
        check(!r.consumed && r.id == 0, "after timeout unmatched key passes through");

        // Escape cancels pending and is consumed.
        t += 5000;
        m.match(new String[] {"ctrl+k"}, 0, false, t);
        r = m.match(new String[] {"escape"}, 0, false, t + 50);
        check(r.consumed && r.id == 0 && !m.isPending(t + 50), "escape cancels and consumes");

        // Auto-repeat while pending neither advances nor cancels g g.
        t += 5000;
        r = m.match(new String[] {"g"}, 0, false, t);
        check(r.consumed && r.id == 0 && m.isPending(t), "first g enters pending");
        r = m.match(new String[] {"g"}, 0, true, t + 50);
        check(r.consumed && r.id == 0 && m.isPending(t + 50), "repeat g stays pending");
        r = m.match(new String[] {"g"}, 0, false, t + 100);
        check(r.consumed && r.id == 5 && !m.isPending(t + 100), "second g completes g g");

        // Removing binding from keymap clears pending even if re-added later.
        t += 5000;
        m.match(new String[] {"ctrl+k"}, 0, false, t);
        check(m.isPending(t), "pending before removal");
        m.setKeymap(new String[] {"g g"}, new int[] {0}, new int[] {5});
        check(!m.isPending(t), "pending cleared when candidates removed");
        m.setKeymap(new String[] {"ctrl+k ctrl+c"}, new int[] {1}, new int[] {2});
        r = m.match(new String[] {"ctrl+c"}, 0, false, t + 50);
        check(!r.consumed && r.id == 0, "stale prefix must not fire after re-add");
    }
}
