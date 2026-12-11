package com.google.android.gms.games.snapshot;

import java.util.List;

public final class SnapshotMetadataBuffer {
    private final List<SnapshotMetadata> items;
    public boolean released;

    public SnapshotMetadataBuffer(List<SnapshotMetadata> items) {
        this.items = items;
    }

    public int getCount() {
        return items.size();
    }

    public SnapshotMetadata get(int index) {
        return items.get(index);
    }

    public void release() {
        released = true;
    }
}
