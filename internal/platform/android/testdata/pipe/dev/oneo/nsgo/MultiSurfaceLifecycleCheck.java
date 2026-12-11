package dev.oneo.nsgo;

import android.content.Context;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.PipedInputStream;
import java.io.PipedOutputStream;
import java.lang.ref.WeakReference;
import java.nio.ByteBuffer;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicReference;

/**
 * Verifies the real NsgoEngine, Protocol, ViewAttachment, TextCache, and NativeStateStore
 * across:
 * 1. Global engine protocol handshake compatibility matrix (matching, older peer degradation,
 *    strict minimum rejection, rejected status, unknown message kinds, mid-stream disconnect).
 * 2. WeakReference GC proof that detached NsgoView / Activity listeners are collectable while
 *    NsgoEngine and its ProcessHandler keep running.
 * 3. Multi-surface attach/detach/reattach with replacement views, surface-tagged frame routing
 *    (including paired PIXEL_FRAME + BATCH), surface destruction isolation, and 64-bit generation fencing.
 */
public final class MultiSurfaceLifecycleCheck {
    public static void main(String[] args) throws Exception {
        handshakeAcceptedAndFeatureBitmap();
        handshakeLegacyDegradation();
        handshakeStrictMinRejectsLegacyPeer();
        handshakeRejectedByPeer();
        handshakeUnknownKindAndDisconnect();
        detachedViewAndActivityCollectableWhileEngineLives();
        multiSurfaceRoutingIsolationAndReplacement();
        replacementViewGenerationFencing();
    }

    /** Matching v2 handshake exchanges engineID, negotiates v2, intersects features, and enables bulk. */
    private static void handshakeAcceptedAndFeatureBitmap() throws Exception {
        PipedOutputStream toEngine = new PipedOutputStream();
        PipedInputStream engineIn = new PipedInputStream(toEngine, 64 * 1024);
        PipedOutputStream engineOutRaw = new PipedOutputStream();
        PipedInputStream fromEngine = new PipedInputStream(engineOutRaw, 64 * 1024);

        NsgoEngine engine = new NsgoEngine(new Context());
        attachFakeRunningProcess(engine, engineIn, engineOutRaw, new ByteArrayInputStream(new byte[0]));
        // Write initial handshake as start() does.
        engine.write(Protocol.ENGINE_HANDSHAKE, Protocol.encodeHandshakeRequest(
                Protocol.PROTOCOL_VERSION, Protocol.PROTOCOL_MIN_VERSION, engine.engineId(), Protocol.SUPPORTED_FEATURES));

        CountDownLatch gotBatch = new CountDownLatch(1);
        CountDownLatch ended = new CountDownLatch(1);
        AtomicReference<IOException> endErr = new AtomicReference<>();
        engine.attachSurface(0, new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) {
                if (kind == Protocol.BATCH) gotBatch.countDown();
            }
            public void onProcessEnded(IOException error) { endErr.set(error); ended.countDown(); }
            public void onLog(String line) {}
        });

        // Read ENGINE_HANDSHAKE frame sent by NsgoEngine.
        DataInputStream wireIn = new DataInputStream(fromEngine);
        int reqKind = wireIn.readUnsignedByte();
        int reqLen = wireIn.readInt();
        byte[] reqPayload = new byte[reqLen];
        wireIn.readFully(reqPayload);
        check(reqKind == Protocol.ENGINE_HANDSHAKE, "expected ENGINE_HANDSHAKE, got " + reqKind);
        DataInputStream req = new DataInputStream(new ByteArrayInputStream(reqPayload));
        int ver = req.readInt();
        int minVer = req.readInt();
        String id = Protocol.readString(req);
        long feats = req.readLong();
        check(ver == Protocol.PROTOCOL_VERSION && minVer == Protocol.PROTOCOL_MIN_VERSION, "handshake version mismatch");
        check(id.equals(engine.engineId()) && !id.isEmpty(), "engineId mismatch");
        check(feats == Protocol.SUPPORTED_FEATURES, "features mismatch");

        // Send accepted handshake reply with a subset of features + an unknown future bit.
        long peerFeatures = Protocol.FEAT_EXTENDED_MESSAGES | Protocol.FEAT_BULK_TRANSFER
                | Protocol.FEAT_MULTI_SURFACE | Protocol.FEAT_GENERATION_FENCING | (1L << 50);
        DataOutputStream wireOut = new DataOutputStream(toEngine);
        writeHandshakeReply(wireOut, Protocol.HANDSHAKE_ACCEPTED, 2, 1, 2, id, peerFeatures, "");
        writeFrame(wireOut, Protocol.BATCH, ByteBuffer.allocate(8).putInt(0).putInt(1).array());
        wireOut.flush();

        check(gotBatch.await(5, TimeUnit.SECONDS), "batch after handshake not delivered");
        check(engine.isHandshakeComplete(), "handshake not marked complete");
        check(engine.negotiatedProtocolVersion() == 2, "negotiated version != 2");
        check(engine.hasFeature(Protocol.FEAT_MULTI_SURFACE), "missing FEAT_MULTI_SURFACE");
        check(engine.hasFeature(Protocol.FEAT_GENERATION_FENCING), "missing FEAT_GENERATION_FENCING");
        check(!engine.hasFeature(Protocol.FEAT_NATIVE_CHECKPOINT), "unadvertised feature enabled");
        check(!engine.hasFeature(1L << 50), "unknown peer bit leaked into negotiated features");

        toEngine.close();
        check(ended.await(5, TimeUnit.SECONDS), "engine did not finish cleanly");
        check(endErr.get() == null, "unexpected error on clean close: " + endErr.get());
        engine.destroy();
    }

    /** Old Go peer (never replies to ENGINE_HANDSHAKE) degrades gracefully to v1 when minVersion <= 1. */
    private static void handshakeLegacyDegradation() throws Exception {
        ByteArrayOutputStream incoming = new ByteArrayOutputStream();
        DataOutputStream wire = new DataOutputStream(incoming);
        writeFrame(wire, Protocol.WANT_FRAME, new byte[0]);
        NsgoEngine engine = new NsgoEngine(new Context());
        attachFakeRunningProcess(engine, new ByteArrayInputStream(incoming.toByteArray()),
                new ByteArrayOutputStream(), new ByteArrayInputStream(new byte[0]));
        CountDownLatch ended = new CountDownLatch(1);
        AtomicInteger frames = new AtomicInteger();
        AtomicReference<IOException> endErr = new AtomicReference<>();
        engine.attachSurface(0, new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) {
                if (kind == Protocol.WANT_FRAME) frames.incrementAndGet();
            }
            public void onProcessEnded(IOException error) { endErr.set(error); ended.countDown(); }
            public void onLog(String line) {}
        });
        check(ended.await(5, TimeUnit.SECONDS), "legacy degradation hung");
        check(endErr.get() == null, "legacy v1 peer rejected: " + endErr.get());
        check(frames.get() == 1, "legacy WANT_FRAME lost");
        check(!engine.isHandshakeComplete() && engine.negotiatedProtocolVersion() == 1,
                "expected degraded v1, got ver=" + engine.negotiatedProtocolVersion());
        engine.destroy();
    }

    /** Strict minVersion > 1 rejects a legacy Go peer that skips EXT_ENGINE_HANDSHAKE. */
    private static void handshakeStrictMinRejectsLegacyPeer() throws Exception {
        ByteArrayOutputStream incoming = new ByteArrayOutputStream();
        DataOutputStream wire = new DataOutputStream(incoming);
        writeFrame(wire, Protocol.WANT_FRAME, new byte[0]);
        NsgoEngine engine = new NsgoEngine(new Context());
        engine.configureProtocolForTest(2, 2, Protocol.SUPPORTED_FEATURES);
        attachFakeRunningProcess(engine, new ByteArrayInputStream(incoming.toByteArray()),
                new ByteArrayOutputStream(), new ByteArrayInputStream(new byte[0]));
        CountDownLatch ended = new CountDownLatch(1);
        AtomicReference<IOException> endErr = new AtomicReference<>();
        AtomicInteger messages = new AtomicInteger();
        engine.attachSurface(0, new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) { messages.incrementAndGet(); }
            public void onProcessEnded(IOException error) { endErr.set(error); ended.countDown(); }
            public void onLog(String line) {}
        });
        check(ended.await(5, TimeUnit.SECONDS), "strict handshake rejection hung");
        check(messages.get() == 0, "legacy message delivered before required handshake");
        check(endErr.get() != null && endErr.get().getMessage().contains("handshake required"),
                "expected actionable handshake diagnostic, got: " + endErr.get());
        check(!engine.isAlive(), "engine stayed alive after strict handshake rejection");
    }

    /** Peer sending HANDSHAKE_REJECTED closes the engine with the peer's diagnostic reason. */
    private static void handshakeRejectedByPeer() throws Exception {
        ByteArrayOutputStream incoming = new ByteArrayOutputStream();
        DataOutputStream wire = new DataOutputStream(incoming);
        writeHandshakeReply(wire, Protocol.HANDSHAKE_REJECTED, 5, 4, 0, "eng-1", 0L,
                "Go supports protocol v4..v5, but Java runtime supports v1..v2");
        NsgoEngine engine = new NsgoEngine(new Context());
        attachFakeRunningProcess(engine, new ByteArrayInputStream(incoming.toByteArray()),
                new ByteArrayOutputStream(), new ByteArrayInputStream(new byte[0]));
        CountDownLatch ended = new CountDownLatch(1);
        AtomicReference<IOException> endErr = new AtomicReference<>();
        engine.attachSurface(0, new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) { throw new AssertionError("no message after rejection"); }
            public void onProcessEnded(IOException error) { endErr.set(error); ended.countDown(); }
            public void onLog(String line) {}
        });
        check(ended.await(5, TimeUnit.SECONDS), "rejected handshake hung");
        check(endErr.get() != null && endErr.get().getMessage().contains("v4..v5"),
                "missing rejection diagnostic: " + endErr.get());
        check(!engine.isAlive(), "engine remained alive after handshake rejection");
    }

    /** Unknown extended message kind and mid-frame disconnect fail cleanly. */
    private static void handshakeUnknownKindAndDisconnect() throws Exception {
        // Unknown extended subkind 250.
        ByteArrayOutputStream unknownExt = new ByteArrayOutputStream();
        DataOutputStream wire = new DataOutputStream(unknownExt);
        writeFrame(wire, Protocol.EXTENDED, new byte[]{(byte) 250, 1, 2});
        NsgoEngine engine1 = new NsgoEngine(new Context());
        attachFakeRunningProcess(engine1, new ByteArrayInputStream(unknownExt.toByteArray()),
                new ByteArrayOutputStream(), new ByteArrayInputStream(new byte[0]));
        CountDownLatch end1 = new CountDownLatch(1);
        AtomicReference<IOException> err1 = new AtomicReference<>();
        engine1.attachSurface(0, new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) {}
            public void onProcessEnded(IOException error) { err1.set(error); end1.countDown(); }
            public void onLog(String line) {}
        });
        check(end1.await(5, TimeUnit.SECONDS), "unknown extended kind hung");
        check(err1.get() != null && err1.get().getMessage().contains("unexpected extended message kind 250"),
                "bad diagnostic for unknown ext kind: " + err1.get());

        // Truncated handshake reply (mid-stream disconnect).
        ByteArrayOutputStream truncated = new ByteArrayOutputStream();
        DataOutputStream wire2 = new DataOutputStream(truncated);
        wire2.writeByte(Protocol.EXTENDED);
        wire2.writeInt(40);
        wire2.writeByte(Protocol.EXT_ENGINE_HANDSHAKE);
        wire2.writeByte(Protocol.HANDSHAKE_ACCEPTED);
        NsgoEngine engine2 = new NsgoEngine(new Context());
        attachFakeRunningProcess(engine2, new ByteArrayInputStream(truncated.toByteArray()),
                new ByteArrayOutputStream(), new ByteArrayInputStream(new byte[0]));
        CountDownLatch end2 = new CountDownLatch(1);
        AtomicReference<IOException> err2 = new AtomicReference<>();
        engine2.attachSurface(0, new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) {}
            public void onProcessEnded(IOException error) { err2.set(error); end2.countDown(); }
            public void onLog(String line) {}
        });
        check(end2.await(5, TimeUnit.SECONDS), "disconnect mid-handshake hung");
        check(err2.get() != null && err2.get().getMessage().contains("incomplete message payload"),
                "bad diagnostic for truncated handshake: " + err2.get());
    }

    /**
     * Issue #3807: proves NsgoEngine (including its reader and stderr logger threads)
     * releases every strong reference to a detached NsgoView / Activity so GC collects it
     * while the engine process and its ProcessHandler keep running.
     */
    private static void detachedViewAndActivityCollectableWhileEngineLives() throws Exception {
        PipedOutputStream toEngine = new PipedOutputStream();
        PipedInputStream engineIn = new PipedInputStream(toEngine, 64 * 1024);
        PipedOutputStream stderrOut = new PipedOutputStream();
        PipedInputStream stderrIn = new PipedInputStream(stderrOut, 64 * 1024);

        NsgoEngine engine = new NsgoEngine(new Context());
        attachFakeRunningProcess(engine, engineIn, new ByteArrayOutputStream(), stderrIn);

        AtomicInteger processMessages = new AtomicInteger();
        CountDownLatch gotProcessMsg = new CountDownLatch(1);
        engine.setProcessHandler(new NsgoEngine.ProcessHandler() {
            public boolean onProcessMessage(int kind, byte[] payload) {
                if (kind == Protocol.SECRET) {
                    processMessages.incrementAndGet();
                    gotProcessMsg.countDown();
                    return true;
                }
                return false;
            }
        });

        // Create and attach an Activity-retaining view listener inside a helper scope so no local slot pins it.
        WeakReference<Object> weakActivity = attachThenDetachDisposableActivity(engine);

        // Drive a stderr line while detached so the logger thread runs with zero retained view references.
        stderrOut.write("background log line\n".getBytes("UTF-8"));
        stderrOut.flush();

        // Trigger GC until the detached Activity + Listener are collected.
        boolean collected = false;
        for (int attempt = 0; attempt < 30; attempt++) {
            System.gc();
            if (weakActivity.get() == null) {
                collected = true;
                break;
            }
            byte[] pressure = new byte[256 * 1024];
            if (pressure[0] == 1) throw new AssertionError("unreachable");
            Thread.sleep(25);
        }
        check(collected, "detached Activity/NsgoView was still strongly retained by NsgoEngine after detachSurface");
        check(engine.isAlive(), "engine stopped when initial surface detached");
        check(engine.attachedSurfaceCount() == 0, "expected 0 attached surfaces after detach");

        // Process-wide messages must still be serviced with 0 surfaces attached.
        DataOutputStream wire = new DataOutputStream(toEngine);
        writeHandshakeReply(wire, Protocol.HANDSHAKE_ACCEPTED, 2, 1, 2, engine.engineId(), Protocol.SUPPORTED_FEATURES, "");
        writeFrame(wire, Protocol.SECRET, new byte[]{1, 2, 3});
        wire.flush();
        check(gotProcessMsg.await(5, TimeUnit.SECONDS), "process handler did not service message while detached");
        check(processMessages.get() == 1, "unexpected process message count");

        toEngine.close();
        stderrOut.close();
        engine.destroy();
    }

    private static WeakReference<Object> attachThenDetachDisposableActivity(NsgoEngine engine) {
        final class FakeActivity {
            final byte[] backing = new byte[64 * 1024];
        }
        final class ActivityBoundListener implements NsgoEngine.Listener {
            final FakeActivity activity = new FakeActivity();
            public void onMessage(int kind, byte[] payload) {}
            public void onProcessEnded(IOException error) {}
            public void onLog(String line) {}
        }
        ActivityBoundListener view = new ActivityBoundListener();
        WeakReference<Object> ref = new WeakReference<>(view.activity);
        long g1 = engine.attachSurface(0, view);
        check(g1 == 1, "first generation should be 1");
        long g2 = engine.detachSurface(0, view);
        check(g2 == 2, "detach generation should advance to 2");
        return ref;
    }

    /**
     * Issue #3808: attaches two independent surfaces simultaneously to one live NsgoEngine,
     * verifies surface-tagged routing (including paired PIXEL_FRAME + BATCH), destroys surface B
     * leaving surface A running, and replaces surface A with a brand-new view on a higher generation.
     */
    private static void multiSurfaceRoutingIsolationAndReplacement() throws Exception {
        PipedOutputStream toEngine = new PipedOutputStream();
        PipedInputStream engineIn = new PipedInputStream(toEngine, 64 * 1024);

        NsgoEngine engine = new NsgoEngine(new Context());
        attachFakeRunningProcess(engine, engineIn, new ByteArrayOutputStream(), new ByteArrayInputStream(new byte[0]));

        List<String> surfaceAEvents = Collections.synchronizedList(new ArrayList<>());
        List<String> surfaceBEvents = Collections.synchronizedList(new ArrayList<>());
        List<String> surfaceAReplacementEvents = Collections.synchronizedList(new ArrayList<>());
        CountDownLatch surfaceAGotBatch = new CountDownLatch(1);
        CountDownLatch surfaceBGotPixelAndBatch = new CountDownLatch(2);
        CountDownLatch surfaceAGotPostDestroy = new CountDownLatch(1);
        CountDownLatch replacementGotResetAndBatch = new CountDownLatch(2);

        NsgoEngine.Listener viewA = new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) {
                surfaceAEvents.add("k=" + kind);
                if (kind == Protocol.BATCH) {
                    if (surfaceAGotBatch.getCount() > 0) surfaceAGotBatch.countDown();
                    else surfaceAGotPostDestroy.countDown();
                }
            }
            public void onProcessEnded(IOException error) {}
            public void onLog(String line) {}
        };
        NsgoEngine.Listener viewB = new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) {
                surfaceBEvents.add("k=" + kind);
                if (kind == Protocol.PIXEL_FRAME || kind == Protocol.BATCH) {
                    surfaceBGotPixelAndBatch.countDown();
                }
            }
            public void onProcessEnded(IOException error) {}
            public void onLog(String line) {}
        };

        long genA = engine.attachSurface(0, viewA);
        int surfaceB = engine.allocateSurfaceId();
        check(surfaceB >= Protocol.SURFACE_CLIENT_BASE, "allocated surface ID below client base: " + surfaceB);
        long genB = engine.attachSurface(surfaceB, viewB);
        check(engine.attachedSurfaceCount() == 2, "expected 2 attached surfaces");
        engine.text.registerSurface(surfaceB, 2.0f);
        engine.stateStore.putVideo(surfaceB, 7, new NativeStateStore.VideoCheckpoint("clip.mp4", 1000, true, 1f, false));
        engine.stateStore.putVideo(0, 7, new NativeStateStore.VideoCheckpoint("main.mp4", 2000, true, 1f, false));

        // Attaching another live view to occupied surface 0 without detaching must throw.
        boolean threw = false;
        try {
            engine.attachSurface(0, viewB);
        } catch (IllegalStateException expected) {
            threw = true;
        }
        check(threw, "attaching a second view to an occupied surface did not throw");

        DataOutputStream wire = new DataOutputStream(toEngine);
        writeHandshakeReply(wire, Protocol.HANDSHAKE_ACCEPTED, 2, 1, 2, engine.engineId(), Protocol.SUPPORTED_FEATURES, "");
        // Send BATCH to surface 0.
        writeFrame(wire, Protocol.BATCH, ByteBuffer.allocate(8).putInt(0).putInt(1).array());
        // Send paired PIXEL_FRAME + BATCH to surface B.
        writeFrame(wire, Protocol.PIXEL_FRAME, new byte[]{0, 0, 0, 1});
        writeFrame(wire, Protocol.BATCH, ByteBuffer.allocate(8).putInt(surfaceB).putInt(2).array());
        wire.flush();

        check(surfaceAGotBatch.await(5, TimeUnit.SECONDS), "surface A did not receive its batch");
        check(surfaceBGotPixelAndBatch.await(5, TimeUnit.SECONDS), "surface B did not receive paired pixel + batch");
        check(surfaceAEvents.equals(Arrays.asList("k=" + Protocol.BATCH)), "surface A saw unexpected frames: " + surfaceAEvents);
        check(surfaceBEvents.equals(Arrays.asList("k=" + Protocol.PIXEL_FRAME, "k=" + Protocol.BATCH)),
                "surface B saw unexpected frames: " + surfaceBEvents);

        // Destroy surface B: cleans up surface B's text cache & checkpoints, leaves surface A healthy.
        engine.endSurface(surfaceB, viewB);
        check(!engine.hasSurface(surfaceB) && engine.hasSurface(0), "surface B end corrupted surface registry");
        check(engine.stateStore.takeVideo(surfaceB, 7) == null, "surface B checkpoint survived endSurface");
        check(engine.stateStore.takeVideo(0, 7) != null, "surface A checkpoint was wiped by surface B end");

        // Frames sent to destroyed surface B are dropped; frames sent to surface A still deliver.
        writeFrame(wire, Protocol.BATCH, ByteBuffer.allocate(8).putInt(surfaceB).putInt(9).array());
        writeFrame(wire, Protocol.BATCH, ByteBuffer.allocate(8).putInt(0).putInt(3).array());
        wire.flush();
        check(surfaceAGotPostDestroy.await(5, TimeUnit.SECONDS), "surface A stopped working after surface B destroyed");
        check(surfaceBEvents.size() == 2, "destroyed surface B still received a frame");

        // Detach viewA from surface 0 and attach a brand-new replacement viewA2 on surface 0!
        long detachGenA = engine.detachSurface(0, viewA);
        NsgoEngine.Listener viewA2 = new NsgoEngine.Listener() {
            public void onMessage(int kind, byte[] payload) {
                surfaceAReplacementEvents.add("k=" + kind);
                if (kind == Protocol.EXTENDED || kind == Protocol.BATCH) {
                    replacementGotResetAndBatch.countDown();
                }
            }
            public void onProcessEnded(IOException error) {}
            public void onLog(String line) {}
        };
        long genA2 = engine.attachSurface(0, viewA2);
        check(genA2 > detachGenA && detachGenA > genA, "generations did not advance monotonically: " + genA + ", " + detachGenA + ", " + genA2);

        ByteArrayOutputStream reset = new ByteArrayOutputStream();
        DataOutputStream rd = new DataOutputStream(reset);
        rd.writeByte(Protocol.EXT_SURFACE_RESET);
        rd.writeInt(0);
        rd.writeLong(genA2);
        writeFrame(wire, Protocol.EXTENDED, reset.toByteArray());
        writeFrame(wire, Protocol.BATCH, ByteBuffer.allocate(8).putInt(0).putInt(4).array());
        wire.flush();
        check(replacementGotResetAndBatch.await(5, TimeUnit.SECONDS), "replacement view did not receive reset + batch");
        check(surfaceAReplacementEvents.equals(Arrays.asList("k=" + Protocol.EXTENDED, "k=" + Protocol.BATCH)),
                "unexpected replacement view events: " + surfaceAReplacementEvents);

        toEngine.close();
        engine.destroy();
    }

    /** Verifies ViewAttachment rejects deltas on a brand-new replacement view until matching EXT_SURFACE_RESET. */
    private static void replacementViewGenerationFencing() {
        ViewAttachment oldView = new ViewAttachment();
        long g1 = oldView.attach(1, false);
        check(oldView.permits(g1), "initial view should permit g1");
        long g2 = oldView.detach(2);
        check(!oldView.permits(g1) && !oldView.permits(g2), "detached view permitted work");

        // Brand-new NsgoView instance attaching to running engine starts waiting for gen 3 reset.
        ViewAttachment newView = new ViewAttachment();
        long g3 = newView.attach(3, true);
        check(g3 == 3 && newView.waiting() && newView.token() == -1, "replacement view accepted delta before reset");
        check(!newView.reset(g1) && !newView.reset(g2), "stale reset unlocked replacement view");
        check(newView.reset(g3) && newView.permits(g3), "matching reset did not unlock replacement view");
        check(!newView.permits(g1) && !newView.permits(g2), "stale generations permitted after reset");
    }

    private static void attachFakeRunningProcess(NsgoEngine engine, InputStream stdout, OutputStream stdin, InputStream stderr) throws Exception {
        java.lang.reflect.Field outField = NsgoEngine.class.getDeclaredField("out");
        outField.setAccessible(true);
        outField.set(engine, new DataOutputStream(stdin));
        java.lang.reflect.Field procField = NsgoEngine.class.getDeclaredField("process");
        procField.setAccessible(true);
        procField.set(engine, new Process() {
            private volatile boolean alive = true;
            public InputStream getInputStream() { return stdout; }
            public InputStream getErrorStream() { return stderr; }
            public OutputStream getOutputStream() { return stdin; }
            public int waitFor() { alive = false; return 0; }
            public int exitValue() { return 0; }
            public boolean isAlive() { return alive; }
            public void destroy() { alive = false; }
        });
    }

    private static void writeHandshakeReply(DataOutputStream out, int status, int ver, int minVer, int negotiated,
            String engineId, long features, String reason) throws IOException {
        ByteArrayOutputStream body = new ByteArrayOutputStream();
        DataOutputStream d = new DataOutputStream(body);
        d.writeByte(Protocol.EXT_ENGINE_HANDSHAKE);
        d.writeByte(status);
        d.writeInt(ver);
        d.writeInt(minVer);
        d.writeInt(negotiated);
        Protocol.writeString(d, engineId);
        d.writeLong(features);
        Protocol.writeString(d, reason);
        writeFrame(out, Protocol.EXTENDED, body.toByteArray());
    }

    private static void writeFrame(DataOutputStream out, int kind, byte[] payload) throws IOException {
        out.writeByte(kind);
        out.writeInt(payload.length);
        out.write(payload);
    }

    private static void check(boolean condition, String message) {
        if (!condition) throw new AssertionError(message);
    }
}
