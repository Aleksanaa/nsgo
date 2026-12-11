package com.google.android.gms.games;

import com.google.android.gms.common.api.ApiException;
import com.google.android.gms.games.snapshot.Snapshot;
import com.google.android.gms.games.snapshot.SnapshotContents;
import com.google.android.gms.games.snapshot.SnapshotMetadata;
import com.google.android.gms.games.snapshot.SnapshotMetadataBuffer;
import com.google.android.gms.games.snapshot.SnapshotMetadataChange;
import com.google.android.gms.tasks.Task;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.IdentityHashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

public final class SnapshotsClient {
    public static final int STATUS_SNAPSHOT_NOT_FOUND = 26570;

    public static final class DataOrConflict<T> {
        private final T data;
        private final SnapshotConflict conflict;

        public static <T> DataOrConflict<T> data(T value) {
            return new DataOrConflict<>(value, null);
        }

        public static <T> DataOrConflict<T> conflict(SnapshotConflict conflict) {
            return new DataOrConflict<>(null, conflict);
        }

        private DataOrConflict(T data, SnapshotConflict conflict) {
            this.data = data;
            this.conflict = conflict;
        }

        public boolean isConflict() {
            return conflict != null;
        }

        public T getData() {
            return data;
        }

        public SnapshotConflict getConflict() {
            return conflict;
        }
    }

    public static final class SnapshotConflict {
        private final String conflictId;
        private final Snapshot snapshot;
        private final Snapshot conflictingSnapshot;
        private final SnapshotContents resolutionContents;

        public SnapshotConflict(
                String conflictId,
                Snapshot snapshot,
                Snapshot conflictingSnapshot,
                SnapshotContents resolutionContents) {
            this.conflictId = conflictId;
            this.snapshot = snapshot;
            this.conflictingSnapshot = conflictingSnapshot;
            this.resolutionContents = resolutionContents;
        }

        public String getConflictId() {
            return conflictId;
        }

        public Snapshot getSnapshot() {
            return snapshot;
        }

        public Snapshot getConflictingSnapshot() {
            return conflictingSnapshot;
        }

        public SnapshotContents getResolutionSnapshotContents() {
            return resolutionContents;
        }
    }

    public final Map<String, byte[]> store = new LinkedHashMap<>();
    public final Set<Snapshot> openSnapshots = Collections.newSetFromMap(new IdentityHashMap<>());
    public final Map<String, Integer> openByName = new LinkedHashMap<>();
    public int overlappingOpens;
    public int discardCalls;
    public int commitCalls;
    public int openCalls;

    // Injectable behaviors for testing.
    public Exception nextOpenError;
    public Exception nextDeleteError;
    public Exception nextCommitError;
    public Exception nextResolveError;
    public SnapshotConflict nextConflict;
    public boolean nextWriteBytesThrows;
    public boolean deferOpens;
    public boolean deferCommits;
    public final ArrayDeque<Runnable> deferredActions = new ArrayDeque<>();

    private Snapshot trackOpen(String name, byte[] data, long tsMs) {
        int cur = openByName.getOrDefault(name, 0);
        if (cur > 0) {
            overlappingOpens++;
        }
        openByName.put(name, cur + 1);
        SnapshotContents contents = new SnapshotContents(data);
        if (nextWriteBytesThrows) {
            nextWriteBytesThrows = false;
            contents.throwOnWrite = true;
        }
        Snapshot snap = new Snapshot(new SnapshotMetadata(name, tsMs), contents);
        openSnapshots.add(snap);
        return snap;
    }

    private void trackClose(Snapshot snap) {
        if (snap == null) return;
        snap.closed = true;
        if (openSnapshots.remove(snap)) {
            String name = snap.getMetadata().getUniqueName();
            int cur = openByName.getOrDefault(name, 0);
            if (cur <= 1) {
                openByName.remove(name);
            } else {
                openByName.put(name, cur - 1);
            }
        }
    }

    public SnapshotConflict makeConflict(String conflictId, String name, byte[] local, long localMs, byte[] remote, long remoteMs) {
        Snapshot localSnap = trackOpen(name, local, localMs);
        Snapshot remoteSnap = trackOpen(name + "#remote", remote, remoteMs);
        return new SnapshotConflict(conflictId, localSnap, remoteSnap, new SnapshotContents(new byte[0]));
    }

    public Task<DataOrConflict<Snapshot>> open(String name, boolean createIfNotFound) {
        openCalls++;
        if (nextOpenError != null) {
            Exception ex = nextOpenError;
            nextOpenError = null;
            return Task.forException(ex);
        }
        if (nextConflict != null) {
            SnapshotConflict c = nextConflict;
            nextConflict = null;
            return Task.forResult(DataOrConflict.conflict(c));
        }
        if (deferOpens) {
            Task<DataOrConflict<Snapshot>> deferred = Task.deferred();
            deferredActions.addLast(() -> {
                byte[] existing = store.get(name);
                if (existing == null && !createIfNotFound) {
                    deferred.completeException(new ApiException(STATUS_SNAPSHOT_NOT_FOUND, "snapshot not found"));
                    return;
                }
                Snapshot snap = trackOpen(name, existing != null ? existing : new byte[0], 1000L);
                deferred.completeResult(DataOrConflict.data(snap));
            });
            return deferred;
        }
        byte[] existing = store.get(name);
        if (existing == null && !createIfNotFound) {
            return Task.forException(new ApiException(STATUS_SNAPSHOT_NOT_FOUND, "snapshot not found"));
        }
        Snapshot snap = trackOpen(name, existing != null ? existing : new byte[0], 1000L);
        return Task.forResult(DataOrConflict.data(snap));
    }

    public Task<SnapshotMetadata> commitAndClose(Snapshot snapshot, SnapshotMetadataChange change) {
        commitCalls++;
        if (nextCommitError != null) {
            Exception ex = nextCommitError;
            nextCommitError = null;
            trackClose(snapshot);
            return Task.forException(ex);
        }
        if (deferCommits) {
            Task<SnapshotMetadata> deferred = Task.deferred();
            deferredActions.addLast(() -> {
                byte[] bytes = snapshot.getSnapshotContents().currentBytes();
                store.put(snapshot.getMetadata().getUniqueName(), bytes);
                trackClose(snapshot);
                deferred.completeResult(snapshot.getMetadata());
            });
            return deferred;
        }
        byte[] bytes = snapshot.getSnapshotContents().currentBytes();
        store.put(snapshot.getMetadata().getUniqueName(), bytes);
        trackClose(snapshot);
        return Task.forResult(snapshot.getMetadata());
    }

    public Task<Void> discardAndClose(Snapshot snapshot) {
        discardCalls++;
        trackClose(snapshot);
        return Task.forResult(null);
    }

    public Task<String> delete(SnapshotMetadata metadata) {
        if (nextDeleteError != null) {
            Exception ex = nextDeleteError;
            nextDeleteError = null;
            return Task.forException(ex);
        }
        if (!store.containsKey(metadata.getUniqueName())) {
            return Task.forException(new ApiException(STATUS_SNAPSHOT_NOT_FOUND, "already gone"));
        }
        store.remove(metadata.getUniqueName());
        return Task.forResult(metadata.getUniqueName());
    }

    public Task<AnnotatedData<SnapshotMetadataBuffer>> load(boolean forceReload) {
        List<SnapshotMetadata> metas = new ArrayList<>();
        for (String name : store.keySet()) {
            metas.add(new SnapshotMetadata(name, 1000L));
        }
        return Task.forResult(new AnnotatedData<>(new SnapshotMetadataBuffer(metas)));
    }

    public Task<DataOrConflict<Snapshot>> resolveConflict(
            String conflictId, String uniqueName, SnapshotMetadataChange change, SnapshotContents contents) {
        if (nextResolveError != null) {
            Exception ex = nextResolveError;
            nextResolveError = null;
            return Task.forException(ex);
        }
        byte[] chosen = contents.currentBytes();
        store.put(uniqueName, Arrays.copyOf(chosen, chosen.length));
        Snapshot resolvedSnap = trackOpen(uniqueName, chosen, 2000L);
        return Task.forResult(DataOrConflict.data(resolvedSnap));
    }

    public void drainDeferred() {
        while (!deferredActions.isEmpty()) {
            deferredActions.pollFirst().run();
        }
    }
}
