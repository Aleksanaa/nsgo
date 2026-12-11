package com.google.android.gms.games.snapshot;

public final class Snapshot {
    private final SnapshotMetadata metadata;
    private final SnapshotContents contents;
    public boolean closed;

    public Snapshot(SnapshotMetadata metadata, SnapshotContents contents) {
        this.metadata = metadata;
        this.contents = contents;
    }

    public SnapshotMetadata getMetadata() {
        return metadata;
    }

    public SnapshotContents getSnapshotContents() {
        return contents;
    }
}
