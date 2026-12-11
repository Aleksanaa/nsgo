package com.google.android.gms.games.snapshot;

import java.io.IOException;
import java.util.Arrays;

public final class SnapshotContents {
    private byte[] data;
    public boolean throwOnWrite;

    public SnapshotContents(byte[] initial) {
        this.data = initial != null ? Arrays.copyOf(initial, initial.length) : new byte[0];
    }

    public byte[] readFully() {
        return Arrays.copyOf(data, data.length);
    }

    public boolean writeBytes(byte[] bytes) throws IOException {
        if (throwOnWrite) {
            throw new IOException("injected writeBytes failure");
        }
        this.data = bytes != null ? Arrays.copyOf(bytes, bytes.length) : new byte[0];
        return true;
    }

    public byte[] currentBytes() {
        return Arrays.copyOf(data, data.length);
    }
}
