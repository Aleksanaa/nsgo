package dev.oneo.nsgo;

import android.content.Context;
import android.os.Bundle;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;

/**
 * Verifies opt-in WebView state checkpoint/restore across detach/reattach resync (#3809):
 * 1. Default (preserveState = false) declines checkpointing and reloads Source.
 * 2. Opt-in (preserveState = true, non-incognito) clears form data, records formStateExcluded,
 *    saves Bundle navigation history, and restores history on recreated WebNode without reloading Source.
 * 3. Incognito (incognito = true) strictly declines checkpointing even when preserveState = true.
 * 4. Host opt-out (store.setEnabled(false)) clears existing checkpoints and declines new ones.
 * 5. Source change while detached discards mismatched checkpoint and loads new Source.
 * 6. Failed restoreState (null or exception) falls back cleanly to loading configured Source.
 */
public final class WebCheckpointCheck {
    private static final WebNode.Reporter NOOP_REPORTER = new WebNode.Reporter() {
        public void report(int kind, String text, WebNode.Navigation navigation) {}
        public void error(String text, WebNode.Navigation navigation, String domain, int code) {}
        public void message(String data, String url) {}
        public void download(String data) {}
        public void askPermissions(String[] permissions, java.util.function.Consumer<Boolean> answer) { answer.accept(false); }
    };

    public static void main(String[] args) throws Exception {
        defaultOptOutReloadsSource();
        optInRestoresNavigationAndExcludesFormState();
        incognitoDeclinesCheckpointEvenWhenOptedIn();
        hostOptOutClearsAndDeclinesCheckpoints();
        sourceChangeDiscardsStaleCheckpoint();
        failedRestoreFallsBackCleanlyToSource();
    }

    private static void defaultOptOutReloadsSource() throws Exception {
        NativeStateStore store = new NativeStateStore();
        WebNode first = new WebNode(new Context(), NOOP_REPORTER);
        first.configure(configStream("https://example.com/home", false, false), true, store, 0, 10);
        first.view.currentUrl = "https://example.com/step2";
        first.view.historySize = 2;
        check(first.checkpoint(store.isEnabled()) == null, "default opt-out must not create checkpoint");
        first.destroy();

        WebNode second = new WebNode(new Context(), NOOP_REPORTER);
        second.configure(configStream("https://example.com/home", false, false), true, store, 0, 10);
        check(second.view.restoreStateCalls == 0, "opt-out recreated view called restoreState");
        check(second.view.loadUrlCalls == 1 && second.view.lastLoadedUrl.equals("https://example.com/home"),
                "opt-out recreated view did not load configured Source");
        second.destroy();
    }

    private static void optInRestoresNavigationAndExcludesFormState() throws Exception {
        NativeStateStore store = new NativeStateStore();
        WebNode first = new WebNode(new Context(), NOOP_REPORTER);
        first.configure(configStream("https://example.com/home", false, true), true, store, 0, 11);
        first.view.currentUrl = "https://example.com/article/42";
        first.view.currentTitle = "Article 42";
        first.view.historySize = 3;

        NativeStateStore.WebCheckpoint cp = first.checkpoint(store.isEnabled());
        check(cp != null, "opted-in non-incognito WebNode returned null checkpoint");
        check(cp.formStateExcluded, "checkpoint did not mark formStateExcluded");
        check(first.view.clearFormDataCalled, "checkpoint did not clear form data");
        check(cp.savedState instanceof Bundle, "checkpoint missing Bundle state");
        check(store.putWeb(0, 11, cp), "store rejected valid checkpoint");
        first.destroy();

        // Recreated WebNode on reattach restores navigation history without reloading initial Source.
        WebNode second = new WebNode(new Context(), NOOP_REPORTER);
        second.configure(configStream("https://example.com/home", false, true), true, store, 0, 11);
        check(second.view.restoreStateCalls == 1, "recreated WebNode did not call restoreState");
        check(second.view.loadUrlCalls == 0, "restored WebNode should not reload initial Source");
        check(second.view.currentUrl.equals("https://example.com/article/42"), "restored URL mismatch: " + second.view.currentUrl);
        check(second.view.historySize == 3 && second.view.canGoBack(), "restored back/forward history lost");
        // Checkpoint is one-shot consumed.
        check(store.takeWeb(0, 11) == null, "checkpoint was not consumed on restore");
        second.destroy();
    }

    private static void incognitoDeclinesCheckpointEvenWhenOptedIn() throws Exception {
        NativeStateStore store = new NativeStateStore();
        WebNode web = new WebNode(new Context(), NOOP_REPORTER);
        web.configure(configStream("https://bank.example/login", true, true), true, store, 0, 12);
        web.view.currentUrl = "https://bank.example/account";
        web.view.historySize = 2;
        check(web.checkpoint(store.isEnabled()) == null, "incognito WebNode must never checkpoint state");
        web.destroy();
    }

    private static void hostOptOutClearsAndDeclinesCheckpoints() throws Exception {
        NativeStateStore store = new NativeStateStore();
        WebNode web = new WebNode(new Context(), NOOP_REPORTER);
        web.configure(configStream("https://example.com/a", false, true), true, store, 0, 13);
        web.view.historySize = 2;
        NativeStateStore.WebCheckpoint cp = web.checkpoint(true);
        check(cp != null && store.putWeb(0, 13, cp) && store.size() == 1, "expected 1 stored checkpoint");
        store.setEnabled(false);
        check(store.size() == 0, "disabling checkpointing did not clear stored entries");
        check(web.checkpoint(store.isEnabled()) == null, "checkpoint succeeded while store disabled");
        web.destroy();
    }

    private static void sourceChangeDiscardsStaleCheckpoint() throws Exception {
        NativeStateStore store = new NativeStateStore();
        WebNode first = new WebNode(new Context(), NOOP_REPORTER);
        first.configure(configStream("https://example.com/old", false, true), true, store, 0, 14);
        first.view.currentUrl = "https://example.com/old/page2";
        first.view.historySize = 2;
        store.putWeb(0, 14, first.checkpoint(true));
        first.destroy();

        // App changed Source while detached -> stale checkpoint must be discarded and new Source loaded.
        WebNode second = new WebNode(new Context(), NOOP_REPORTER);
        second.configure(configStream("https://example.com/new", false, true), true, store, 0, 14);
        check(second.view.restoreStateCalls == 0, "stale checkpoint restored despite Source change");
        check(second.view.loadUrlCalls == 1 && second.view.lastLoadedUrl.equals("https://example.com/new"),
                "new Source was not loaded after mismatch");
        second.destroy();
    }

    private static void failedRestoreFallsBackCleanlyToSource() throws Exception {
        NativeStateStore store = new NativeStateStore();
        WebNode first = new WebNode(new Context(), NOOP_REPORTER);
        first.configure(configStream("https://example.com/fallback", false, true), true, store, 0, 15);
        first.view.currentUrl = "https://example.com/fallback/deep";
        first.view.historySize = 2;
        store.putWeb(0, 15, first.checkpoint(true));
        first.destroy();

        WebNode second = new WebNode(new Context(), NOOP_REPORTER);
        second.view.failRestoreState = true;
        second.configure(configStream("https://example.com/fallback", false, true), true, store, 0, 15);
        check(second.view.restoreStateCalls == 1, "expected restoreState attempt");
        check(second.view.loadUrlCalls == 1 && second.view.lastLoadedUrl.equals("https://example.com/fallback"),
                "failed restoreState did not fall back to loading Source");
        second.destroy();
    }

    private static DataInputStream configStream(String src, boolean incognito, boolean preserveState) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream out = new DataOutputStream(bytes);
        Protocol.writeString(out, src);
        Protocol.writeString(out, "");
        Protocol.writeString(out, "");
        Protocol.writeString(out, "");
        Protocol.writeString(out, "");
        Protocol.writeString(out, "");
        Protocol.writeString(out, "");
        int flags = incognito ? 8 : 0;
        out.writeByte(flags);
        Protocol.writeString(out, "");
        Protocol.writeString(out, "");
        Protocol.writeString(out, "");
        out.writeInt(0);
        out.writeByte(preserveState ? 1 : 0);
        return new DataInputStream(new ByteArrayInputStream(bytes.toByteArray()));
    }

    private static void check(boolean ok, String message) {
        if (!ok) throw new AssertionError(message);
    }
}
