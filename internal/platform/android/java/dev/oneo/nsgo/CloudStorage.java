package dev.oneo.nsgo;

import android.app.Activity;
import android.util.Base64;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.nio.charset.StandardCharsets;
import java.util.ArrayDeque;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicBoolean;
import org.json.JSONArray;
import org.json.JSONObject;

/** Reflection bridge for Google Play Games Services v2 Saved Games (SnapshotsClient), backing package cloud on Android without adding a compile-time Play Services dependency to the NSGo runtime. When Play Games Services is not on the classpath or the user is not signed in, every operation reports "unavailable" and writes are never silently dropped. */
final class CloudStorage {
    private CloudStorage() {}

    interface Reporter {
        void report(byte[] json);
    }

    private interface SnapshotReadHandler {
        void onData(byte[] bytes) throws Exception;

        void onNotFound();

        void onError(String code, String detail);

        void onConflict();
    }

    private interface KvTask {
        void run(Runnable onDone) throws Exception;
    }

    private static final class PendingConflict {
        final String uniqueName;
        final Object resolutionContents;

        PendingConflict(String uniqueName, Object resolutionContents) {
            this.uniqueName = uniqueName;
            this.resolutionContents = resolutionContents;
        }
    }

    private static final String PLAY_GAMES_CLASS = "com.google.android.gms.games.PlayGames";
    private static final String METADATA_CHANGE_BUILDER =
            "com.google.android.gms.games.snapshot.SnapshotMetadataChange$Builder";
    private static final String ON_COMPLETE_LISTENER_CLASS =
            "com.google.android.gms.tasks.OnCompleteListener";
    private static final String KV_SNAPSHOT = "__nsgo_cloud_kv__";

    // CommonStatusCodes / GamesClientStatusCodes values mapped to package cloud errors.
    private static final int STATUS_SIGN_IN_REQUIRED = 4;
    private static final int STATUS_NETWORK_ERROR = 7;
    private static final int STATUS_TIMEOUT = 15;
    private static final int STATUS_CANCELED = 16;
    private static final int STATUS_API_NOT_CONNECTED = 17;
    private static final int LEGACY_STATUS_SNAPSHOT_NOT_FOUND = 4000;
    private static final int STATUS_CLIENT_RECONNECT_REQUIRED = 26502;
    private static final int STATUS_NETWORK_ERROR_OPERATION_FAILED = 26504;
    private static final int STATUS_NETWORK_ERROR_NO_DATA = 26507;
    private static final int STATUS_SNAPSHOT_NOT_FOUND = 26570;
    private static final int STATUS_SNAPSHOT_FOLDER_UNAVAILABLE = 26575;

    private static final Runnable NOOP = () -> {};

    /** Whether the last probe found Play Games signed in, which the environment's second capability byte carries (bit 128). */
    static volatile boolean signedIn;

    /** Pending conflict resolution handles keyed by conflict ID while Go resolves a conflict. */
    private static final Map<String, PendingConflict> pendingConflicts = new ConcurrentHashMap<>();

    /** Single-flight FIFO queue serializing all operations that touch KV_SNAPSHOT. */
    private static final Object kvLock = new Object();
    private static final ArrayDeque<Runnable> kvQueue = new ArrayDeque<>();
    private static boolean kvInFlight;
    private static boolean kvDraining;

    /** Reports whether the Play Games v2 runtime classes are present on the classpath. */
    static boolean isSdkPresent() {
        try {
            Class.forName(PLAY_GAMES_CLASS);
            return true;
        } catch (Throwable ignored) {
            return false;
        }
    }

    /** Probes Play Games sign-in status and reports {"type":"state","available":...}. */
    static void probeState(Activity activity, Reporter reporter) {
        if (activity == null || !isSdkPresent()) {
            reportState(reporter, false);
            return;
        }
        try {
            Class<?> playGames = Class.forName(PLAY_GAMES_CLASS);
            Method getSignIn = playGames.getMethod("getGamesSignInClient", Activity.class);
            Object signInClient = getSignIn.invoke(null, activity);
            Object task = signInClient.getClass().getMethod("isAuthenticated").invoke(signInClient);
            addCompleteListener(task, completedTask -> {
                try {
                    if (!isTaskSuccessful(completedTask)) {
                        reportState(reporter, false);
                        return;
                    }
                    Object result = taskResult(completedTask);
                    boolean authed = result != null
                            && Boolean.TRUE.equals(result.getClass().getMethod("isAuthenticated").invoke(result));
                    reportState(reporter, authed);
                } catch (Throwable ignored) {
                    reportState(reporter, false);
                }
            });
        } catch (Throwable ignored) {
            reportState(reporter, false);
        }
    }

    /** Dispatches one EXT_CLOUD_STORAGE JSON command from package cloud. */
    static void handle(Activity activity, byte[] payload, Reporter reporter) {
        long id = 0;
        try {
            JSONObject cmd = new JSONObject(new String(payload, StandardCharsets.UTF_8));
            id = cmd.optLong("id");
            String op = cmd.optString("op");
            if (activity == null || !isSdkPresent()) {
                replyError(reporter, id, "unavailable", "");
                return;
            }
            Object client = getSnapshotsClient(activity);
            if (client == null) {
                replyError(reporter, id, "unavailable", "");
                return;
            }
            long reqId = id;
            switch (op) {
                case "read_file":
                    readSnapshot(client, reqId, cmd.optString("name"), reporter);
                    break;
                case "write_file": {
                    byte[] data = Base64.decode(cmd.optString("data"), Base64.DEFAULT);
                    writeSnapshot(client, reqId, cmd.optString("name"), data, reporter);
                    break;
                }
                case "delete_file":
                    deleteSnapshot(client, reqId, cmd.optString("name"), reporter);
                    break;
                case "list_files":
                    listSnapshots(client, reqId, reporter);
                    break;
                case "get": {
                    String key = cmd.optString("key");
                    enqueueKv(reqId, reporter, onDone -> readKv(client, reqId, key, reporter, onDone));
                    break;
                }
                case "set": {
                    String key = cmd.optString("key");
                    byte[] val = Base64.decode(cmd.optString("data"), Base64.DEFAULT);
                    enqueueKv(reqId, reporter, onDone -> writeKv(client, reqId, key, val, false, reporter, onDone));
                    break;
                }
                case "delete": {
                    String key = cmd.optString("key");
                    enqueueKv(reqId, reporter, onDone -> writeKv(client, reqId, key, null, true, reporter, onDone));
                    break;
                }
                case "keys":
                    enqueueKv(reqId, reporter, onDone -> listKvKeys(client, reqId, reporter, onDone));
                    break;
                case "resolve": {
                    String conflictId = cmd.optString("conflictId");
                    byte[] chosen = Base64.decode(cmd.optString("data"), Base64.DEFAULT);
                    PendingConflict pending = pendingConflicts.get(conflictId);
                    if (pending != null && KV_SNAPSHOT.equals(pending.uniqueName)) {
                        enqueueKv(
                                reqId,
                                reporter,
                                onDone -> resolveConflict(client, reqId, conflictId, chosen, reporter, onDone));
                    } else {
                        resolveConflict(client, reqId, conflictId, chosen, reporter, NOOP);
                    }
                    break;
                }
                default:
                    replyError(reporter, reqId, "unavailable", "unsupported op: " + op);
            }
        } catch (Throwable t) {
            replyError(reporter, id, "failed", messageOf(t));
        }
    }

    private static void enqueueKv(long id, Reporter reporter, KvTask task) {
        synchronized (kvLock) {
            kvQueue.addLast(() -> {
                AtomicBoolean finished = new AtomicBoolean(false);
                Runnable doneOnce = () -> {
                    if (finished.compareAndSet(false, true)) {
                        finishKv();
                    }
                };
                try {
                    task.run(doneOnce);
                } catch (Throwable t) {
                    replyError(reporter, id, "failed", messageOf(t));
                    doneOnce.run();
                }
            });
        }
        drainKv();
    }

    private static void finishKv() {
        synchronized (kvLock) {
            kvInFlight = false;
        }
        drainKv();
    }

    private static void drainKv() {
        synchronized (kvLock) {
            if (kvDraining) {
                return;
            }
            kvDraining = true;
        }
        try {
            while (true) {
                Runnable next;
                synchronized (kvLock) {
                    if (kvInFlight) {
                        kvDraining = false;
                        return;
                    }
                    next = kvQueue.pollFirst();
                    if (next == null) {
                        kvDraining = false;
                        return;
                    }
                    kvInFlight = true;
                }
                try {
                    next.run();
                } catch (Throwable t) {
                    synchronized (kvLock) {
                        kvInFlight = false;
                    }
                }
            }
        } catch (Throwable t) {
            synchronized (kvLock) {
                kvDraining = false;
            }
            throw t;
        }
    }

    private static Object getSnapshotsClient(Activity activity) {
        try {
            Class<?> playGames = Class.forName(PLAY_GAMES_CLASS);
            Method getSnapshots = playGames.getMethod("getSnapshotsClient", Activity.class);
            return getSnapshots.invoke(null, activity);
        } catch (Throwable ignored) {
            return null;
        }
    }

    private static void openAndReadSnapshot(
            Object client, long id, String name, Reporter reporter, SnapshotReadHandler handler) throws Exception {
        // SnapshotsClient.open(name, false) -> Task<DataOrConflict<Snapshot>>
        Method open = client.getClass().getMethod("open", String.class, boolean.class);
        Object task = open.invoke(client, name, false);
        addCompleteListener(task, completed -> {
            try {
                if (!isTaskSuccessful(completed)) {
                    if (isSnapshotNotFound(completed)) {
                        handler.onNotFound();
                        return;
                    }
                    handler.onError(errorCodeForTaskFailure(completed), taskErrorDetail(completed));
                    return;
                }
                Object doc = taskResult(completed);
                if (doc == null) {
                    handler.onNotFound();
                    return;
                }
                if (isConflict(doc)) {
                    reportSnapshotConflict(client, id, name, getConflict(doc), reporter);
                    handler.onConflict();
                    return;
                }
                Object snapshot = getData(doc);
                if (snapshot == null) {
                    handler.onNotFound();
                    return;
                }
                byte[] bytes;
                try {
                    Object contents = snapshot.getClass().getMethod("getSnapshotContents").invoke(snapshot);
                    bytes = (byte[]) contents.getClass().getMethod("readFully").invoke(contents);
                } finally {
                    discardAndCloseQuietly(client, snapshot);
                }
                handler.onData(bytes != null ? bytes : new byte[0]);
            } catch (Throwable t) {
                handler.onError("failed", messageOf(t));
            }
        });
    }

    private static void readSnapshot(Object client, long id, String name, Reporter reporter) throws Exception {
        openAndReadSnapshot(client, id, name, reporter, new SnapshotReadHandler() {
            @Override
            public void onData(byte[] bytes) throws Exception {
                JSONObject r = new JSONObject();
                r.put("type", "reply");
                r.put("id", id);
                r.put("data", Base64.encodeToString(bytes, Base64.NO_WRAP));
                reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
            }

            @Override
            public void onNotFound() {
                replyError(reporter, id, "not_found", "");
            }

            @Override
            public void onError(String code, String detail) {
                replyError(reporter, id, code, detail);
            }

            @Override
            public void onConflict() {}
        });
    }

    private static void writeSnapshot(Object client, long id, String name, byte[] data, Reporter reporter)
            throws Exception {
        Method open = client.getClass().getMethod("open", String.class, boolean.class);
        Object task = open.invoke(client, name, true);
        addCompleteListener(task, completed -> {
            try {
                if (!isTaskSuccessful(completed)) {
                    replyTaskError(reporter, id, completed);
                    return;
                }
                Object doc = taskResult(completed);
                if (doc == null) {
                    replyError(reporter, id, "unavailable", "snapshot open returned null");
                    return;
                }
                if (isConflict(doc)) {
                    reportSnapshotConflict(client, id, name, getConflict(doc), reporter);
                    return;
                }
                Object snapshot = getData(doc);
                if (snapshot == null) {
                    replyError(reporter, id, "unavailable", "snapshot open returned null");
                    return;
                }
                boolean committed = false;
                try {
                    Object contents = snapshot.getClass().getMethod("getSnapshotContents").invoke(snapshot);
                    contents.getClass().getMethod("writeBytes", byte[].class).invoke(contents, (Object) data);
                    Object built = buildMetadataChange();
                    Method commit = findMethod(client.getClass(), "commitAndClose", 2);
                    Object commitTask = commit.invoke(client, snapshot, built);
                    committed = true;
                    addCompleteListener(commitTask, done -> {
                        try {
                            if (!isTaskSuccessful(done)) {
                                replyTaskError(reporter, id, done);
                                return;
                            }
                            replyOk(reporter, id);
                        } catch (Throwable t) {
                            replyError(reporter, id, "failed", messageOf(t));
                        }
                    });
                } finally {
                    if (!committed) {
                        discardAndCloseQuietly(client, snapshot);
                    }
                }
            } catch (Throwable t) {
                replyError(reporter, id, "failed", messageOf(t));
            }
        });
    }

    private static void deleteSnapshot(Object client, long id, String name, Reporter reporter) throws Exception {
        Method open = client.getClass().getMethod("open", String.class, boolean.class);
        Object task = open.invoke(client, name, false);
        addCompleteListener(task, completed -> {
            try {
                if (!isTaskSuccessful(completed)) {
                    if (isSnapshotNotFound(completed)) {
                        replyOk(reporter, id);
                        return;
                    }
                    replyTaskError(reporter, id, completed);
                    return;
                }
                Object doc = taskResult(completed);
                if (doc == null) {
                    replyOk(reporter, id);
                    return;
                }
                if (isConflict(doc)) {
                    reportSnapshotConflict(client, id, name, getConflict(doc), reporter);
                    return;
                }
                Object snapshot = getData(doc);
                if (snapshot == null) {
                    replyOk(reporter, id);
                    return;
                }
                Object meta;
                try {
                    meta = snapshot.getClass().getMethod("getMetadata").invoke(snapshot);
                } finally {
                    discardAndCloseQuietly(client, snapshot);
                }
                Method del = findMethod(client.getClass(), "delete", 1);
                Object delTask = del.invoke(client, meta);
                addCompleteListener(delTask, done -> {
                    try {
                        if (!isTaskSuccessful(done)) {
                            if (isSnapshotNotFound(done)) {
                                replyOk(reporter, id);
                                return;
                            }
                            replyTaskError(reporter, id, done);
                            return;
                        }
                        replyOk(reporter, id);
                    } catch (Throwable t) {
                        replyError(reporter, id, "failed", messageOf(t));
                    }
                });
            } catch (Throwable t) {
                replyError(reporter, id, "failed", messageOf(t));
            }
        });
    }

    private static void listSnapshots(Object client, long id, Reporter reporter) throws Exception {
        Method load = client.getClass().getMethod("load", boolean.class);
        Object task = load.invoke(client, false);
        addCompleteListener(task, completed -> {
            try {
                if (!isTaskSuccessful(completed)) {
                    replyTaskError(reporter, id, completed);
                    return;
                }
                Object annotated = taskResult(completed);
                Object buf = annotated != null ? annotated.getClass().getMethod("get").invoke(annotated) : null;
                JSONArray files = new JSONArray();
                if (buf != null) {
                    try {
                        int count = (Integer) buf.getClass().getMethod("getCount").invoke(buf);
                        Method get = buf.getClass().getMethod("get", int.class);
                        for (int i = 0; i < count; i++) {
                            Object meta = get.invoke(buf, i);
                            String uniqueName = (String) meta.getClass().getMethod("getUniqueName").invoke(meta);
                            if (uniqueName != null && !KV_SNAPSHOT.equals(uniqueName)) {
                                files.put(uniqueName);
                            }
                        }
                    } finally {
                        releaseQuietly(buf);
                    }
                }
                JSONObject r = new JSONObject();
                r.put("type", "reply");
                r.put("id", id);
                r.put("files", files);
                reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
            } catch (Throwable t) {
                replyError(reporter, id, "failed", messageOf(t));
            }
        });
    }

    private static void readKv(Object client, long id, String key, Reporter reporter, Runnable onDone)
            throws Exception {
        openAndReadSnapshot(client, id, KV_SNAPSHOT, reporter, new SnapshotReadHandler() {
            @Override
            public void onData(byte[] bytes) throws Exception {
                try {
                    JSONObject kv = bytes.length > 0
                            ? new JSONObject(new String(bytes, StandardCharsets.UTF_8))
                            : new JSONObject();
                    if (!kv.has(key)) {
                        replyError(reporter, id, "not_found", "");
                        return;
                    }
                    JSONObject r = new JSONObject();
                    r.put("type", "reply");
                    r.put("id", id);
                    r.put("data", kv.getString(key));
                    reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
                } finally {
                    onDone.run();
                }
            }

            @Override
            public void onNotFound() {
                replyError(reporter, id, "not_found", "");
                onDone.run();
            }

            @Override
            public void onError(String code, String detail) {
                replyError(reporter, id, code, detail);
                onDone.run();
            }

            @Override
            public void onConflict() {
                onDone.run();
            }
        });
    }

    private static void writeKv(
            Object client, long id, String key, byte[] value, boolean delete, Reporter reporter, Runnable onDone)
            throws Exception {
        Method open = client.getClass().getMethod("open", String.class, boolean.class);
        Object task = open.invoke(client, KV_SNAPSHOT, !delete);
        addCompleteListener(task, completed -> {
            boolean handedOff = false;
            try {
                if (!isTaskSuccessful(completed)) {
                    if (delete && isSnapshotNotFound(completed)) {
                        replyOk(reporter, id);
                        return;
                    }
                    replyTaskError(reporter, id, completed);
                    return;
                }
                Object doc = taskResult(completed);
                if (doc == null) {
                    if (delete) {
                        replyOk(reporter, id);
                    } else {
                        replyError(reporter, id, "unavailable", "snapshot open returned null");
                    }
                    return;
                }
                if (isConflict(doc)) {
                    reportSnapshotConflict(client, id, KV_SNAPSHOT, getConflict(doc), reporter);
                    return;
                }
                Object snapshot = getData(doc);
                if (snapshot == null) {
                    if (delete) {
                        replyOk(reporter, id);
                    } else {
                        replyError(reporter, id, "unavailable", "snapshot open returned null");
                    }
                    return;
                }
                boolean closed = false;
                try {
                    Object contents = snapshot.getClass().getMethod("getSnapshotContents").invoke(snapshot);
                    byte[] existing = (byte[]) contents.getClass().getMethod("readFully").invoke(contents);
                    JSONObject kv = existing != null && existing.length > 0
                            ? new JSONObject(new String(existing, StandardCharsets.UTF_8))
                            : new JSONObject();
                    if (delete) {
                        if (!kv.has(key)) {
                            discardAndCloseQuietly(client, snapshot);
                            closed = true;
                            replyOk(reporter, id);
                            return;
                        }
                        kv.remove(key);
                    } else {
                        kv.put(key, Base64.encodeToString(value != null ? value : new byte[0], Base64.NO_WRAP));
                    }
                    contents.getClass()
                            .getMethod("writeBytes", byte[].class)
                            .invoke(contents, (Object) kv.toString().getBytes(StandardCharsets.UTF_8));
                    Object built = buildMetadataChange();
                    Method commit = findMethod(client.getClass(), "commitAndClose", 2);
                    Object commitTask = commit.invoke(client, snapshot, built);
                    closed = true;
                    addCompleteListener(commitTask, done -> {
                        try {
                            if (!isTaskSuccessful(done)) {
                                replyTaskError(reporter, id, done);
                                return;
                            }
                            replyOk(reporter, id);
                        } catch (Throwable t) {
                            replyError(reporter, id, "failed", messageOf(t));
                        } finally {
                            onDone.run();
                        }
                    });
                    handedOff = true;
                } finally {
                    if (!closed) {
                        discardAndCloseQuietly(client, snapshot);
                    }
                }
            } catch (Throwable t) {
                replyError(reporter, id, "failed", messageOf(t));
            } finally {
                if (!handedOff) {
                    onDone.run();
                }
            }
        });
    }

    private static void listKvKeys(Object client, long id, Reporter reporter, Runnable onDone) throws Exception {
        openAndReadSnapshot(client, id, KV_SNAPSHOT, reporter, new SnapshotReadHandler() {
            @Override
            public void onData(byte[] bytes) throws Exception {
                try {
                    JSONArray keys = new JSONArray();
                    if (bytes.length > 0) {
                        JSONObject kv = new JSONObject(new String(bytes, StandardCharsets.UTF_8));
                        JSONArray names = kv.names();
                        if (names != null) {
                            keys = names;
                        }
                    }
                    JSONObject r = new JSONObject();
                    r.put("type", "reply");
                    r.put("id", id);
                    r.put("keys", keys);
                    reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
                } finally {
                    onDone.run();
                }
            }

            @Override
            public void onNotFound() {
                try {
                    JSONObject r = new JSONObject();
                    r.put("type", "reply");
                    r.put("id", id);
                    r.put("keys", new JSONArray());
                    reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
                } catch (Throwable t) {
                    replyError(reporter, id, "failed", messageOf(t));
                } finally {
                    onDone.run();
                }
            }

            @Override
            public void onError(String code, String detail) {
                replyError(reporter, id, code, detail);
                onDone.run();
            }

            @Override
            public void onConflict() {
                onDone.run();
            }
        });
    }

    private static void reportSnapshotConflict(
            Object client, long id, String name, Object conflict, Reporter reporter) throws Exception {
        String conflictId = (String) conflict.getClass().getMethod("getConflictId").invoke(conflict);
        Object localSnap = conflict.getClass().getMethod("getSnapshot").invoke(conflict);
        Object remoteSnap = conflict.getClass().getMethod("getConflictingSnapshot").invoke(conflict);
        Object resolutionContents =
                conflict.getClass().getMethod("getResolutionSnapshotContents").invoke(conflict);
        byte[] localBytes;
        byte[] remoteBytes;
        long localMs;
        long remoteMs;
        String uniqueName = name;
        try {
            Object localContents = localSnap.getClass().getMethod("getSnapshotContents").invoke(localSnap);
            Object remoteContents = remoteSnap.getClass().getMethod("getSnapshotContents").invoke(remoteSnap);
            localBytes = (byte[]) localContents.getClass().getMethod("readFully").invoke(localContents);
            remoteBytes = (byte[]) remoteContents.getClass().getMethod("readFully").invoke(remoteContents);
            Object localMeta = localSnap.getClass().getMethod("getMetadata").invoke(localSnap);
            Object remoteMeta = remoteSnap.getClass().getMethod("getMetadata").invoke(remoteSnap);
            localMs = (Long) localMeta.getClass().getMethod("getLastModifiedTimestamp").invoke(localMeta);
            remoteMs = (Long) remoteMeta.getClass().getMethod("getLastModifiedTimestamp").invoke(remoteMeta);
            Object metaName = localMeta.getClass().getMethod("getUniqueName").invoke(localMeta);
            if (metaName instanceof String && !((String) metaName).isEmpty()) {
                uniqueName = (String) metaName;
            }
        } finally {
            discardAndCloseQuietly(client, localSnap);
            discardAndCloseQuietly(client, remoteSnap);
        }
        pendingConflicts.put(conflictId, new PendingConflict(uniqueName, resolutionContents));

        String localB64 = Base64.encodeToString(localBytes != null ? localBytes : new byte[0], Base64.NO_WRAP);
        String remoteB64 = Base64.encodeToString(remoteBytes != null ? remoteBytes : new byte[0], Base64.NO_WRAP);

        JSONObject c = new JSONObject();
        c.put("type", "conflict");
        c.put("conflictId", conflictId);
        c.put("name", name);
        c.put("local", localB64);
        c.put("remote", remoteB64);
        c.put("localTimeMs", localMs);
        c.put("remoteTimeMs", remoteMs);
        reporter.report(c.toString().getBytes(StandardCharsets.UTF_8));

        JSONObject r = new JSONObject();
        r.put("type", "reply");
        r.put("id", id);
        r.put("error", "conflict");
        r.put("name", name);
        r.put("local", localB64);
        r.put("remote", remoteB64);
        r.put("localTimeMs", localMs);
        r.put("remoteTimeMs", remoteMs);
        reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
    }

    private static void resolveConflict(
            Object client, long id, String conflictId, byte[] chosen, Reporter reporter, Runnable onDone)
            throws Exception {
        PendingConflict pending = pendingConflicts.remove(conflictId);
        if (pending == null) {
            replyError(reporter, id, "not_found", "unknown conflict id");
            onDone.run();
            return;
        }
        boolean handedOff = false;
        try {
            pending.resolutionContents
                    .getClass()
                    .getMethod("writeBytes", byte[].class)
                    .invoke(pending.resolutionContents, (Object) chosen);
            Object built = buildMetadataChange();
            Method resolve = findMethod(client.getClass(), "resolveConflict", 4);
            Object task = resolve.invoke(client, conflictId, pending.uniqueName, built, pending.resolutionContents);
            addCompleteListener(task, done -> {
                try {
                    if (!isTaskSuccessful(done)) {
                        replyTaskError(reporter, id, done);
                        return;
                    }
                    Object doc = taskResult(done);
                    if (doc != null) {
                        if (isConflict(doc)) {
                            reportSnapshotConflict(client, id, pending.uniqueName, getConflict(doc), reporter);
                            return;
                        }
                        Object resolvedSnap = getData(doc);
                        if (resolvedSnap != null) {
                            discardAndCloseQuietly(client, resolvedSnap);
                        }
                    }
                    replyOk(reporter, id);
                } catch (Throwable t) {
                    replyError(reporter, id, "failed", messageOf(t));
                } finally {
                    onDone.run();
                }
            });
            handedOff = true;
        } finally {
            if (!handedOff) {
                onDone.run();
            }
        }
    }

    private static Object buildMetadataChange() throws Exception {
        Object change = Class.forName(METADATA_CHANGE_BUILDER).getDeclaredConstructor().newInstance();
        return change.getClass().getMethod("build").invoke(change);
    }

    private static boolean isConflict(Object doc) throws Exception {
        return Boolean.TRUE.equals(doc.getClass().getMethod("isConflict").invoke(doc));
    }

    private static Object getConflict(Object doc) throws Exception {
        return doc.getClass().getMethod("getConflict").invoke(doc);
    }

    private static Object getData(Object doc) throws Exception {
        return doc.getClass().getMethod("getData").invoke(doc);
    }

    private static boolean isTaskSuccessful(Object task) throws Exception {
        return task != null && Boolean.TRUE.equals(task.getClass().getMethod("isSuccessful").invoke(task));
    }

    private static boolean isTaskCanceled(Object task) {
        if (task == null) {
            return false;
        }
        try {
            return Boolean.TRUE.equals(task.getClass().getMethod("isCanceled").invoke(task));
        } catch (Throwable ignored) {
            return false;
        }
    }

    private static Object taskResult(Object task) throws Exception {
        return task.getClass().getMethod("getResult").invoke(task);
    }

    private static Throwable taskException(Object task) {
        if (task == null) {
            return null;
        }
        try {
            Object ex = task.getClass().getMethod("getException").invoke(task);
            return ex instanceof Throwable ? (Throwable) ex : null;
        } catch (Throwable ignored) {
            return null;
        }
    }

    private static Throwable unwrap(Throwable error) {
        while (error instanceof InvocationTargetException && error.getCause() != null) {
            error = error.getCause();
        }
        return error;
    }

    private static Integer statusCodeOf(Throwable error) {
        if (error == null) {
            return null;
        }
        try {
            Method getStatusCode = error.getClass().getMethod("getStatusCode");
            Object value = getStatusCode.invoke(error);
            if (value instanceof Number) {
                return ((Number) value).intValue();
            }
        } catch (Throwable ignored) {}
        return null;
    }

    private static boolean isSnapshotNotFound(Object task) {
        if (isTaskCanceled(task)) {
            return false;
        }
        Integer status = statusCodeOf(unwrap(taskException(task)));
        return status != null
                && (status == STATUS_SNAPSHOT_NOT_FOUND || status == LEGACY_STATUS_SNAPSHOT_NOT_FOUND);
    }

    private static String errorCodeForTaskFailure(Object task) {
        if (isTaskCanceled(task)) {
            return "unavailable";
        }
        Throwable ex = unwrap(taskException(task));
        if (ex == null) {
            return "unavailable";
        }
        Integer status = statusCodeOf(ex);
        if (status != null) {
            switch (status) {
                case STATUS_SIGN_IN_REQUIRED:
                case STATUS_NETWORK_ERROR:
                case STATUS_TIMEOUT:
                case STATUS_CANCELED:
                case STATUS_API_NOT_CONNECTED:
                case STATUS_CLIENT_RECONNECT_REQUIRED:
                case STATUS_NETWORK_ERROR_OPERATION_FAILED:
                case STATUS_NETWORK_ERROR_NO_DATA:
                case STATUS_SNAPSHOT_FOLDER_UNAVAILABLE:
                    return "unavailable";
                default:
                    return "failed";
            }
        }
        return "failed";
    }

    private static String taskErrorDetail(Object task) {
        Throwable ex = unwrap(taskException(task));
        if (ex == null) {
            return isTaskCanceled(task) ? "canceled" : "";
        }
        Integer status = statusCodeOf(ex);
        String msg = ex.getMessage();
        if (status != null) {
            if (msg != null && !msg.isEmpty()) {
                return "status " + status + ": " + msg;
            }
            return "status " + status;
        }
        return msg != null && !msg.isEmpty() ? msg : ex.toString();
    }

    private static void replyTaskError(Reporter reporter, long id, Object task) {
        replyError(reporter, id, errorCodeForTaskFailure(task), taskErrorDetail(task));
    }

    private static String messageOf(Throwable error) {
        Throwable cause = unwrap(error);
        if (cause == null) {
            return "";
        }
        String msg = cause.getMessage();
        return msg != null && !msg.isEmpty() ? msg : cause.toString();
    }

    private static void discardAndCloseQuietly(Object client, Object snapshot) {
        if (client == null || snapshot == null) {
            return;
        }
        try {
            Method discard = findMethod(client.getClass(), "discardAndClose", 1);
            discard.invoke(client, snapshot);
        } catch (Throwable ignored) {}
    }

    private static void releaseQuietly(Object releasable) {
        if (releasable == null) {
            return;
        }
        try {
            releasable.getClass().getMethod("release").invoke(releasable);
        } catch (Throwable ignored) {}
    }

    private interface TaskCallback {
        void onComplete(Object task);
    }

    private static void addCompleteListener(Object task, TaskCallback cb) throws Exception {
        Class<?> listenerClass = Class.forName(ON_COMPLETE_LISTENER_CLASS);
        Object proxy = Proxy.newProxyInstance(
                listenerClass.getClassLoader(),
                new Class<?>[] {listenerClass},
                (p, method, args) -> {
                    switch (method.getName()) {
                        case "onComplete":
                            if (args != null && args.length == 1) {
                                cb.onComplete(args[0]);
                            }
                            return null;
                        case "toString":
                            return "CloudStorage.OnCompleteListener";
                        case "hashCode":
                            return System.identityHashCode(p);
                        case "equals":
                            return args != null && args.length == 1 && p == args[0];
                        default:
                            return null;
                    }
                });
        task.getClass().getMethod("addOnCompleteListener", listenerClass).invoke(task, proxy);
    }

    private static Method findMethod(Class<?> cls, String name, int paramCount) throws NoSuchMethodException {
        for (Method m : cls.getMethods()) {
            if (m.getName().equals(name) && m.getParameterCount() == paramCount) {
                return m;
            }
        }
        throw new NoSuchMethodException(cls.getName() + "." + name + "/" + paramCount);
    }

    private static void reportState(Reporter reporter, boolean available) {
        signedIn = available;
        try {
            JSONObject s = new JSONObject();
            s.put("type", "state");
            s.put("available", available);
            reporter.report(s.toString().getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {}
    }

    private static void replyOk(Reporter reporter, long id) {
        try {
            JSONObject r = new JSONObject();
            r.put("type", "reply");
            r.put("id", id);
            reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {}
    }

    private static void replyError(Reporter reporter, long id, String code, String detail) {
        try {
            JSONObject r = new JSONObject();
            r.put("type", "reply");
            r.put("id", id);
            r.put("error", code);
            if (detail != null && !detail.isEmpty()) r.put("detail", detail);
            reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {}
    }
}
