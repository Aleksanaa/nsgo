package dev.oneo.nsgo;

final class CanvasImages<T> {
    static final int LIMIT = 64;
    final class Lease implements AutoCloseable {
        final T value;
        Lease(T v) { this.value = v; }
        @Override public void close() {}
    }
    Lease acquire(String key) { return null; }
    boolean isKept(String key) { return false; }
}
