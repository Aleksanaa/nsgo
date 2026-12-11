package com.google.android.gms.games.snapshot;

public final class SnapshotMetadata {
    private final String uniqueName;
    private final long lastModifiedMs;

    public SnapshotMetadata(String uniqueName, long lastModifiedMs) {
        this.uniqueName = uniqueName;
        this.lastModifiedMs = lastModifiedMs;
    }

    public String getUniqueName() {
        return uniqueName;
    }

    public long getLastModifiedTimestamp() {
        return lastModifiedMs;
    }
}
