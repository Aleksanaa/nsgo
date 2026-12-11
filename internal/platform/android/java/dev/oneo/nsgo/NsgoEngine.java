package dev.oneo.nsgo;

import android.app.Activity;
import android.content.BroadcastReceiver;
import android.content.ComponentCallbacks2;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.res.Configuration;
import android.net.LocalSocket;
import android.util.Log;

import java.io.BufferedInputStream;
import java.io.BufferedOutputStream;
import java.io.BufferedReader;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.TimeZone;
import java.util.UUID;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicLong;
import java.util.concurrent.locks.ReentrantReadWriteLock;

/**
 * Owns one NSGo process, its pipe, protocol handshake, text caches, opt-in
 * native state checkpoints, and the registry of attached NsgoView surfaces.
 *
 * A host may keep this object in an Application or foreground service so the
 * app runs while no Activity or NsgoView is attached. The engine holds only
 * the application Context and releases every strong reference to a view when
 * that view detaches, allowing destroyed Activities to be garbage-collected.
 */
public final class NsgoEngine {
    private static final String TAG = "nsgo";
    /** Running engines by lifetime token, so embedded apps never receive one another's actions. */
    private static final ConcurrentHashMap<String, NsgoEngine> liveActions = new ConcurrentHashMap<>();
    private final String liveActionToken = UUID.randomUUID().toString();
    /** Stable engine identifier exchanged in the startup protocol handshake. */
    private final String engineId = UUID.randomUUID().toString();

    /** Receives surface-scoped and fallback messages from the Go process on the engine reader thread. */
    interface Listener {
        void onMessage(int kind, byte[] payload);

        /** The process ended, by itself or through destroy; called once, after the last message. */
        void onProcessEnded(IOException error);

        void onLog(String line);

        /** A recording's sender has sent its reports. */
        default void onRecordingEnded() {}

        /** A dataSync foreground service session ended. */
        default void onDataSyncEnded() {}

        /** A mediaPlayback foreground service session ended. */
        default void onMediaPlaybackEnded() {}

        /** Returns the Activity currently hosting this surface, or null if none. */
        default Activity currentActivity() { return null; }

        /** Called when the engine's billing bridge is installed or removed. */
        default void onBillingBridgeChanged() {}
    }

    /**
     * Handles process-wide Go-to-Java messages using only the application Context
     * (never retaining an Activity or NsgoView) so process services keep running
     * while zero surfaces are attached.
     */
    interface ProcessHandler {
        /** Returns true if the message was handled at process scope. */
        boolean onProcessMessage(int kind, byte[] payload);

        /** Called when the engine ends or is destroyed so process-level resources are released. */
        default void onEngineClosed() {}
    }

    private final Context application;
    final TextCache text;
    final NativeStateStore stateStore = new NativeStateStore();
    private final ConcurrentHashMap<Integer, Listener> surfaces = new ConcurrentHashMap<>();
    private final ConcurrentHashMap<Integer, AtomicLong> surfaceGenerations = new ConcurrentHashMap<>();
    private final AtomicInteger nextClientSurface = new AtomicInteger(Protocol.SURFACE_CLIENT_BASE);
    private volatile ProcessHandler processHandler;
    private volatile NsgoBillingBridge billingBridge;
    private final ArrayList<byte[]> pendingPurchaseUpdates = new ArrayList<>();
    /** Active log sink while a view is attached or draining stderr at process exit; cleared immediately on detach. */
    private volatile Listener logRecipient;

    private Process process;
    private LocalSocket socket;
    /** The development socket's input; a started process's comes from the process. */
    private InputStream input;
    private DataOutputStream out;
    private volatile boolean bulkReady;
    private final Object bulkTransfer = new Object();
    private final ReentrantReadWriteLock bulkPriority = new ReentrantReadWriteLock(true);
    private boolean readerStarted;
    private boolean closed;
    /** Tells the process of the device's time zone changes while it runs. */
    private BroadcastReceiver zones;
    /** Forwards ComponentCallbacks2 memory warnings while the process runs. */
    private ComponentCallbacks2 memoryCallbacks;
    /** The app's data directory, which its process was started with. */
    private File data;
    /** Identifies this test even if its TestMain never starts the Go host. */
    private String testRun;

    // Protocol version and feature handshake state.
    private int protocolVersion = Protocol.PROTOCOL_VERSION;
    private int minProtocolVersion = Protocol.PROTOCOL_MIN_VERSION;
    private long supportedFeatures = Protocol.SUPPORTED_FEATURES;
    private volatile int negotiatedVersion;
    private volatile long negotiatedFeatures;
    private volatile boolean handshakeComplete;

    /** Creates an engine without retaining an Activity or another UI context. */
    public NsgoEngine(Context context) {
        if (context == null) throw new NullPointerException("context");
        application = context.getApplicationContext();
        text = new TextCache(application.getResources().getDisplayMetrics().density);
    }

    /** Returns the application context held by this engine (never an Activity). */
    Context applicationContext() {
        return application;
    }

    /** Returns this engine's unique protocol identifier exchanged at startup. */
    public String engineId() {
        return engineId;
    }

    /** Enables or disables opt-in WebView and media player state checkpointing across detach/reattach. */
    public void setStateCheckpointingEnabled(boolean enabled) {
        stateStore.setEnabled(enabled);
    }

    /** Reports whether opt-in native state checkpointing is allowed on this engine. */
    public boolean isStateCheckpointingEnabled() {
        return stateStore.isEnabled();
    }

    /**
     * Installs or removes the host's in-app billing bridge (Google Play Billing).
     * Safe to call before or after the engine starts. While a bridge is installed,
     * attached views advertise Env.CanPurchase() = true and forward core purchase
     * requests and asynchronous transaction updates through it. Pass null to remove.
     */
    public void setBillingBridge(NsgoBillingBridge bridge) {
        NsgoBillingBridge prev;
        List<Listener> listeners = null;
        synchronized (this) {
            if (closed || billingBridge == bridge) return;
            prev = billingBridge;
            billingBridge = bridge;
            if (bridge == null) {
                pendingPurchaseUpdates.clear();
            }
            if (!surfaces.isEmpty()) {
                listeners = snapshotListeners();
            }
        }
        if (prev != null) {
            prev.setTransactionUpdateListener(null);
        }
        if (bridge != null) {
            bridge.setTransactionUpdateListener(tx -> emitPurchaseUpdate(bridge, tx));
        }
        if (listeners != null) {
            for (Listener l : listeners) {
                l.onBillingBridgeChanged();
            }
        }
    }

    /** Returns the currently registered billing bridge, or null when none is installed. */
    public NsgoBillingBridge getBillingBridge() {
        return billingBridge;
    }

    /** Reports whether an embedded billing bridge is currently installed on this engine. */
    boolean hasBillingBridge() {
        return billingBridge != null;
    }

    /** Returns the live Activity for surfaceId (or any attached surface), without retaining it. */
    Activity currentActivityFor(int surfaceId) {
        Listener target = surfaceListener(surfaceId);
        if (target != null) {
            Activity a = target.currentActivity();
            if (a != null) return a;
        }
        Listener fallback = anyListener();
        return fallback != null ? fallback.currentActivity() : null;
    }

    private void emitPurchaseUpdate(NsgoBillingBridge source, NsgoBillingBridge.Transaction tx) {
        if (tx == null) return;
        byte[] encoded = Purchases.encodeUpdate(tx);
        if (encoded == null) return;
        synchronized (this) {
            if (closed || billingBridge != source) return;
            if (out == null) {
                pendingPurchaseUpdates.add(encoded);
                return;
            }
        }
        write(Protocol.PURCHASE_REPLY, encoded);
    }

    private void flushPendingPurchaseUpdates() {
        List<byte[]> queued;
        synchronized (this) {
            if (pendingPurchaseUpdates.isEmpty() || out == null || closed) return;
            queued = new ArrayList<>(pendingPurchaseUpdates);
            pendingPurchaseUpdates.clear();
        }
        for (byte[] update : queued) {
            write(Protocol.PURCHASE_REPLY, update);
        }
    }

    /** Overrides protocol bounds for compatibility matrix tests before start. */
    synchronized void configureProtocolForTest(int version, int minVersion, long features) {
        this.protocolVersion = version;
        this.minProtocolVersion = minVersion;
        this.supportedFeatures = features;
    }

    /** Returns the negotiated protocol version (0 before handshake or first peer message). */
    int negotiatedProtocolVersion() {
        return negotiatedVersion;
    }

    /** Returns the negotiated protocol feature bitmap. */
    long negotiatedFeatures() {
        return negotiatedFeatures;
    }

    /** Reports whether the negotiated handshake enabled featureBit. */
    boolean hasFeature(long featureBit) {
        return (negotiatedFeatures & featureBit) != 0;
    }

    /** Reports whether an explicit v2+ handshake completed with the Go peer. */
    boolean isHandshakeComplete() {
        return handshakeComplete;
    }

    /** Installs a process-wide message handler (must not retain any Activity or NsgoView). */
    void setProcessHandler(ProcessHandler handler) {
        processHandler = handler;
    }

    /** Allocates a unique surface ID for an independent attached NsgoView. */
    int allocateSurfaceId() {
        return nextClientSurface.getAndIncrement();
    }

    /** Reports whether surfaceId currently has an attached view. */
    boolean hasSurface(int surfaceId) {
        return surfaces.containsKey(surfaceId);
    }

    /** Returns the number of currently attached surfaces. */
    int attachedSurfaceCount() {
        return surfaces.size();
    }

    /** Returns the next strictly monotonic 64-bit generation for surfaceId. */
    long nextGeneration(int surfaceId) {
        return surfaceGenerations.computeIfAbsent(surfaceId, k -> new AtomicLong(0)).incrementAndGet();
    }

    /**
     * Starts the process; an engine starts one only. NsgoView supplies the immutable launch config, to which this adds the device's time zone as TZ, as Go reads it from nowhere else; the zone follows in TIME_ZONE, then again whenever it changes.
     */
    synchronized void start(ProcessBuilder builder) throws IOException {
        if (!canStart()) throw new IllegalStateException(closed ? "engine is destroyed" : "engine has started its process");
        builder.environment().put("TZ", TimeZone.getDefault().getID());
        testRun = builder.environment().get("NSGO_TEST_RUN");
        process = builder.start();
        out = new DataOutputStream(new BufferedOutputStream(process.getOutputStream()));
        String dir = builder.environment().get("NSGO_DATA_DIR");
        data = dir == null ? application.getFilesDir() : new File(dir);
        sendHandshake();
        watchTimeZone();
        watchMemory();
        flushPendingPurchaseUpdates();
        liveActions.put(liveActionToken, this);
    }

    /** Starts serving the host process over its adb-forwarded socket. */
    synchronized void start(LocalSocket peer) throws IOException {
        if (!canStart()) throw new IllegalStateException("engine already started");
        socket = peer;
        input = socket.getInputStream();
        out = new DataOutputStream(new BufferedOutputStream(socket.getOutputStream()));
        data = application.getFilesDir();
        sendHandshake();
        watchTimeZone();
        watchMemory();
        flushPendingPurchaseUpdates();
    }

    private void sendHandshake() {
        write(Protocol.ENGINE_HANDSHAKE, Protocol.encodeHandshakeRequest(
                protocolVersion, minProtocolVersion, engineId, supportedFeatures));
    }

    /**
     * Sends the zone now and as ACTION_TIMEZONE_CHANGED reports it, until the process ends: a zone Go cannot load from the system's tzdata still gets its current offset, and a change between the launch and the receiver's registration is not lost.
     */
    private void watchTimeZone() {
        zones = new BroadcastReceiver() {
            @Override
            public void onReceive(Context context, Intent intent) {
                // The intent's ID is the new zone; the process's default may not have followed it yet.
                String id = intent.getStringExtra(Intent.EXTRA_TIMEZONE);
                timeZone(id != null ? TimeZone.getTimeZone(id) : TimeZone.getDefault());
            }
        };
        // A system broadcast, which the receiver hears without being exported.
        application.registerReceiver(zones, new IntentFilter(Intent.ACTION_TIMEZONE_CHANGED));
        timeZone(TimeZone.getDefault());
    }

    private void timeZone(TimeZone zone) {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream d = new DataOutputStream(bytes);
        try {
            Protocol.writeString(d, zone.getID());
            d.writeInt(zone.getOffset(System.currentTimeMillis()) / 1000);
        } catch (IOException impossible) {
            throw new AssertionError(impossible);
        }
        write(Protocol.TIME_ZONE, bytes.toByteArray());
    }

    /** Stops telling the process of the zone's changes, as it ends; it is safe to call twice. */
    private synchronized void unwatchTimeZone() {
        if (zones == null) return;
        application.unregisterReceiver(zones);
        zones = null;
    }

    private void watchMemory() {
        memoryCallbacks = new ComponentCallbacks2() {
            @Override
            public void onTrimMemory(int level) {
                int pressure = Protocol.memoryPressureOfTrim(level);
                if (pressure != 0) memoryPressure(pressure);
            }

            @Override
            public void onConfigurationChanged(Configuration newConfig) {}

            @Override
            public void onLowMemory() {
                memoryPressure(Protocol.MEMORY_PRESSURE_CRITICAL);
            }
        };
        application.registerComponentCallbacks(memoryCallbacks);
    }

    private void memoryPressure(int level) {
        write(Protocol.MEMORY_PRESSURE, new byte[]{(byte) level});
    }

    private synchronized void unwatchMemory() {
        if (memoryCallbacks == null) return;
        application.unregisterComponentCallbacks(memoryCallbacks);
        memoryCallbacks = null;
    }

    /** Where the app's recordings go: under its data directory, the host's storage root. */
    synchronized File recordings() {
        return data == null ? null : new File(data, "recordings");
    }

    /** Tells attached views to check whether the ended recording was their last keeper. */
    void recordingEnded() {
        for (Listener l : snapshotListeners()) l.onRecordingEnded();
    }

    /** Tells attached views to check whether an ended dataSync session was their last keeper. */
    void dataSyncEnded() {
        for (Listener l : snapshotListeners()) l.onDataSyncEnded();
    }

    /** Tells attached views to check whether an ended mediaPlayback session was their last keeper. */
    void mediaPlaybackEnded() {
        for (Listener l : snapshotListeners()) l.onMediaPlaybackEnded();
    }

    private List<Listener> snapshotListeners() {
        return new ArrayList<>(surfaces.values());
    }

    /** Says whether the engine has neither started a process nor been destroyed. */
    synchronized boolean canStart() {
        return !closed && process == null && socket == null;
    }

    /** Binds surface 0 to next (convenience wrapper over attachSurface(0, next)). */
    synchronized long attach(Listener next) {
        return attachSurface(0, next);
    }

    /**
     * Registers next on surfaceId, assigns a strictly increasing 64-bit attachment
     * generation, and starts the pipe reader/logger threads once the process runs.
     * Multiple distinct surfaceIds may attach simultaneously; replacing an existing
     * surface requires detaching the prior view first.
     */
    synchronized long attachSurface(int surfaceId, Listener next) {
        if (next == null) throw new NullPointerException("listener");
        if (closed) throw new IllegalStateException("engine is destroyed");
        Listener existing = surfaces.get(surfaceId);
        if (existing != null && existing != next) {
            throw new IllegalStateException("surface " + surfaceId + " already has an attached NsgoView; detach it first or attach a new surface ID");
        }
        surfaces.put(surfaceId, next);
        if (logRecipient == null || surfaceId == 0) logRecipient = next;
        long generation = nextGeneration(surfaceId);
        startReadersLocked();
        return generation;
    }

    /**
     * Releases the engine's strong reference to current on surfaceId immediately
     * (so its Activity and View hierarchy can be garbage-collected) and bumps
     * the surface's 64-bit generation fence.
     */
    synchronized long detachSurface(int surfaceId, Listener current) {
        if (current != null) {
            surfaces.remove(surfaceId, current);
            if (logRecipient == current) {
                logRecipient = anyListener();
            }
        }
        return nextGeneration(surfaceId);
    }

    /**
     * Permanently ends a non-primary surface, releasing its listener, text cache,
     * and any stored native state checkpoints without affecting other surfaces.
     */
    synchronized void endSurface(int surfaceId, Listener current) {
        detachSurface(surfaceId, current);
        if (surfaceId != 0) {
            text.removeSurface(surfaceId);
        }
        stateStore.clearSurface(surfaceId);
    }

    private void startReadersLocked() {
        if (readerStarted || (process == null && socket == null)) return;
        readerStarted = true;
        Process running = process;
        InputStream source = running != null ? running.getInputStream() : input;
        Thread reader = new Thread(() -> read(source), "nsgo-reader");
        reader.setDaemon(true);
        reader.start();
        if (running != null) {
            // Never capture a Listener/NsgoView here so detached Activities can be collected.
            Thread logger = new Thread(() -> log(running), "nsgo-log");
            logger.setDaemon(true);
            logger.start();
        }
    }

    private Listener anyListener() {
        Listener primary = surfaces.get(0);
        if (primary != null) return primary;
        for (Listener l : surfaces.values()) return l;
        return null;
    }

    private Listener surfaceListener(int surfaceId) {
        Listener exact = surfaces.get(surfaceId);
        if (exact != null) return exact;
        // Go-opened WindowManager overlays (1..SURFACE_CLIENT_BASE-1) are hosted by surface 0.
        if (surfaceId > 0 && surfaceId < Protocol.SURFACE_CLIENT_BASE) {
            return surfaces.get(0);
        }
        // Pre-handshake legacy v1 peers (without FEAT_MULTI_SURFACE) deliver to surface 0.
        if (!hasFeature(Protocol.FEAT_MULTI_SURFACE)) {
            return surfaces.get(0);
        }
        return null;
    }

    private void dispatchLog(String line) {
        Listener sink = logRecipient;
        if (sink != null) {
            sink.onLog(line);
            return;
        }
        Listener fallback = anyListener();
        if (fallback != null) {
            fallback.onLog(line);
        } else {
            Log.i(TAG, line);
        }
    }

    /** Says whether the process is running and the engine has not been closed. */
    public synchronized boolean isAlive() {
        return !closed && (process != null ? process.isAlive() : socket != null && out != null);
    }

    /** Writes a message, letting text replies pass between bulk reply fragments. */
    void write(int kind, byte[] payload) {
        if (kind == Protocol.TEXT_REPLY) {
            bulkPriority.writeLock().lock();
            try {
                writeFrame(kind, payload, 0, payload.length, false);
            } finally {
                bulkPriority.writeLock().unlock();
            }
        } else if (bulkReady && payload.length > Protocol.BULK_CHUNK &&
                (kind == Protocol.FOLDER_REPLY || kind == Protocol.FETCHED)) {
            synchronized (bulkTransfer) {
                for (int offset = 0; offset < payload.length; ) {
                    int length = Math.min(Protocol.BULK_CHUNK, payload.length - offset);
                    bulkPriority.readLock().lock();
                    try {
                        if (!writeFrame(kind, payload, offset, length, true)) return;
                    } finally {
                        bulkPriority.readLock().unlock();
                    }
                    offset += length;
                }
            }
        } else {
            writeFrame(kind, payload, 0, payload.length, false);
        }
    }

    private synchronized boolean writeFrame(int kind, byte[] payload, int offset, int length, boolean fragment) {
        if (out == null || closed) return false;
        try {
            out.writeByte(fragment ? Protocol.BULK_REPLY : kind);
            out.writeInt(length + (fragment ? Protocol.BULK_HEADER : 0));
            if (fragment) {
                out.writeByte(kind);
                out.writeInt(payload.length);
                out.writeInt(offset);
            }
            out.write(payload, offset, length);
            out.flush();
            return true;
        } catch (IOException e) {
            Log.w(TAG, "app process unreachable", e);
            return false;
        }
    }

    /** Delivers a Live Update action without manufacturing an Activity. */
    static boolean deliverLiveAction(String token, byte[] press) {
        NsgoEngine engine = token == null ? null : liveActions.get(token);
        return press != null && engine != null && engine.writeLiveAction(press);
    }

    /** Identifies this engine's notification actions for this process lifetime. */
    String liveActionToken() { return liveActionToken; }

    private synchronized boolean writeLiveAction(byte[] press) {
        if (closed || process == null || !process.isAlive() || out == null) return false;
        write(Protocol.LIVE_REPORT, press);
        return true;
    }

    /**
     * Stops the process and releases the pipe; it is safe to call twice. Attached views hear of it through onProcessEnded once the reader has passed the last message, or at once if no reader runs.
     */
    public void destroy() {
        List<Listener> idle = null;
        ProcessHandler handler = null;
        NsgoBillingBridge detachedBridge = null;
        // Its recording's file is finished, for the next process to hear of.
        RecordingService.ownerEnded(this);
        BackgroundDownloadService.ownerEnded(this);
        DataSyncService.ownerEnded(this);
        MediaPlaybackService.ownerEnded(this);
        synchronized (this) {
            if (closed) return;
            closed = true;
            detachedBridge = billingBridge;
            billingBridge = null;
            pendingPurchaseUpdates.clear();
            liveActions.remove(liveActionToken, this);
            if (socket != null) AndroidHostDev.closeSocket(socket);
            text.close();
            stateStore.clearAll();
            if (out != null) {
                try {
                    out.close();
                } catch (IOException ignored) {
                    // The process is being destroyed.
                }
                out = null;
            }
            if (process != null) process.destroy();
            unwatchTimeZone();
            unwatchMemory();
            // Without a reader, nothing else tells the views or process handler.
            if (!readerStarted) {
                idle = snapshotListeners();
                surfaces.clear();
                logRecipient = null;
                handler = processHandler;
                processHandler = null;
            }
        }
        if (detachedBridge != null) detachedBridge.setTransactionUpdateListener(null);
        if (handler != null) handler.onEngineClosed();
        if (idle != null) {
            for (Listener l : idle) l.onProcessEnded(null);
        }
    }

    private void handleHandshakeReply(byte[] payload) throws IOException {
        Protocol.HandshakeReply reply = Protocol.decodeHandshakeReply(payload, 1);
        if (reply.status != Protocol.HANDSHAKE_ACCEPTED) {
            String why = reply.reason == null || reply.reason.isEmpty()
                    ? "incompatible protocol version (Go v" + reply.minSupportedVersion + "..v" + reply.protocolVersion + ")"
                    : reply.reason;
            throw new IOException("NSGo protocol handshake rejected: " + why);
        }
        if (reply.negotiatedVersion < minProtocolVersion || reply.negotiatedVersion > protocolVersion) {
            throw new IOException("NSGo protocol handshake rejected: negotiated version v" + reply.negotiatedVersion
                    + " is outside Java supported range v" + minProtocolVersion + "..v" + protocolVersion);
        }
        negotiatedVersion = reply.negotiatedVersion;
        negotiatedFeatures = reply.negotiatedFeatures & supportedFeatures;
        handshakeComplete = true;
        if ((negotiatedFeatures & Protocol.FEAT_BULK_TRANSFER) != 0) {
            bulkReady = true;
        }
    }

    private void read(InputStream source) {
        IOException failure = null;
        ArrayList<byte[]> pendingPixels = new ArrayList<>();
        try (DataInputStream in = new DataInputStream(new BufferedInputStream(source))) {
            Protocol.BulkReader bulk = new Protocol.BulkReader();
            for (Protocol.Message message; (message = Protocol.readMessage(in, bulk)) != null; ) {
                if (message.kind == Protocol.EXTENDED && message.payload.length >= 1
                        && (message.payload[0] & 0xff) == Protocol.EXT_ENGINE_HANDSHAKE) {
                    handleHandshakeReply(message.payload);
                    continue;
                }
                if (!handshakeComplete && negotiatedVersion == 0) {
                    if (minProtocolVersion > 1) {
                        throw new IOException("NSGo protocol handshake required: peer sent message kind " + message.kind
                                + " without handshake (Java requires at least protocol v" + minProtocolVersion + ")");
                    }
                    // Pre-handshake legacy Go peer: degrade gracefully to protocol v1.
                    negotiatedVersion = 1;
                }
                // An empty EXT_BULK is Go's hello: the acknowledgement tells it this runtime reads bulk fragments.
                if (message.kind == Protocol.EXTENDED && message.payload.length == 1
                        && (message.payload[0] & 0xff) == Protocol.EXT_BULK) {
                    write(Protocol.BULK_REPLY, new byte[0]);
                    bulkReady = true;
                    continue;
                }
                if (message.kind == Protocol.EXTENDED && (message.payload[0] & 0xff) == Protocol.EXT_DOWNLOAD) {
                    BackgroundDownloadService.message(application, this, Arrays.copyOfRange(message.payload, 1, message.payload.length));
                    continue;
                }
                if (message.kind == Protocol.EXTENDED && (message.payload[0] & 0xff) == Protocol.EXT_DATA_SYNC) {
                    DataSyncService.message(application, this, Arrays.copyOfRange(message.payload, 1, message.payload.length));
                    continue;
                }
                if (message.kind == Protocol.TEXT_REQUEST) {
                    write(Protocol.TEXT_REPLY, text.request(message.payload));
                    continue;
                }
                if (message.kind == Protocol.RELEASE) {
                    try {
                        text.release(message.payload);
                    } catch (IOException e) {
                        Log.w(TAG, "invalid text release from app", e);
                    }
                    continue;
                }
                if (message.kind == Protocol.PIXEL_FRAME) {
                    // Paired with the immediately following BATCH (serialized by Go's mountMu).
                    pendingPixels.add(message.payload);
                    continue;
                }
                if (message.kind == Protocol.BATCH) {
                    int targetId = Protocol.surfaceIdOfMessage(Protocol.BATCH, message.payload);
                    Listener target = targetId >= 0 ? surfaceListener(targetId) : anyListener();
                    if (target != null) {
                        for (int i = 0; i < pendingPixels.size(); i++) {
                            target.onMessage(Protocol.PIXEL_FRAME, pendingPixels.get(i));
                        }
                        target.onMessage(message.kind, message.payload);
                    }
                    pendingPixels.clear();
                    continue;
                }
                int targetId = Protocol.surfaceIdOfMessage(message.kind, message.payload);
                if (targetId >= 0) {
                    Listener target = surfaceListener(targetId);
                    if (target != null) target.onMessage(message.kind, message.payload);
                    continue;
                }
                ProcessHandler handler = processHandler;
                if (handler != null && handler.onProcessMessage(message.kind, message.payload)) {
                    continue;
                }
                Listener fallback = anyListener();
                if (fallback != null) {
                    fallback.onMessage(message.kind, message.payload);
                }
            }
            bulk.end();
        } catch (IOException e) {
            failure = e;
        }
        // A corrupt pipe or rejected handshake cannot be resynchronized; do not leave its writer running.
        if (failure != null) destroy();
        text.close();
        stateStore.clearAll();
        RecordingService.ownerEnded(this);
        BackgroundDownloadService.ownerEnded(this);
        DataSyncService.ownerEnded(this);
        MediaPlaybackService.ownerEnded(this);
        List<Listener> attached;
        ProcessHandler handler;
        NsgoBillingBridge detachedBridge;
        synchronized (this) {
            if (socket != null) AndroidHostDev.closeSocket(socket);
            attached = snapshotListeners();
            surfaces.clear();
            handler = processHandler;
            processHandler = null;
            detachedBridge = billingBridge;
            billingBridge = null;
            pendingPurchaseUpdates.clear();
            out = null;
            liveActions.remove(liveActionToken, this);
            unwatchTimeZone();
            unwatchMemory();
        }
        if (detachedBridge != null) detachedBridge.setTransactionUpdateListener(null);
        if (handler != null) handler.onEngineClosed();
        if (failure != null && testRun != null && !testRun.isEmpty()) {
            dispatchLog("nsgo-test-error " + testRun + " " + failure.getMessage());
        }
        for (Listener l : attached) {
            l.onProcessEnded(failure);
        }
    }

    private void log(Process running) {
        boolean marked = false;
        try {
            try (BufferedReader err = new BufferedReader(new InputStreamReader(running.getErrorStream()))) {
                for (String line; (line = err.readLine()) != null; ) {
                    if (testRun != null && (line.startsWith("nsgo-test-exit " + testRun + " ") || line.startsWith("nsgo-test-error " + testRun + " "))) {
                        marked = true;
                    }
                    // stdout may reach EOF before stderr's buffered tail, so stderr drains to the active log recipient before clearing it.
                    dispatchLog(line);
                }
            } catch (IOException ignored) {
                // The process ended.
            }
            // Logcat stays open after the child exits. Report an unmarked exit only after draining stderr, so its panic and stack precede it.
            String reason;
            try {
                reason = "the test process ended without its exit code (status " + running.waitFor() + ")";
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                reason = "interrupted while waiting for the test process's exit code";
            }
            boolean report;
            synchronized (this) {
                report = !closed && !marked && testRun != null && !testRun.isEmpty();
            }
            if (report) {
                dispatchLog("nsgo-test-error " + testRun + " " + reason);
            }
        } finally {
            synchronized (this) {
                if (surfaces.isEmpty()) logRecipient = null;
            }
        }
    }
}
