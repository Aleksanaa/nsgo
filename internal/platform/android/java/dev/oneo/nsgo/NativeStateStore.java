package dev.oneo.nsgo;

import java.util.Iterator;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Objects;

/**
 * Process-scoped, in-memory checkpoint store owned by NsgoEngine for opt-in
 * stateful native views (WebView navigation history and media player playback
 * position) across surface detach and reattach resync.
 *
 * Holds no View, Activity, or Context references. Checkpointing is strictly
 * opt-in per component (PreserveState) and may be disabled process-wide by the
 * embedding host. Incognito web views and form state are never checkpointed.
 */
final class NativeStateStore {
    static final int MAX_ENTRIES = 64;

    /** Non-sensitive navigation checkpoint for an opted-in, non-incognito WebView. */
    static final class WebCheckpoint {
        final String sourceKey;
        final String url;
        final String title;
        /** Opaque serialized history state (android.os.Bundle on Android); never holds UI objects. */
        final Object savedState;
        /** Explicit policy marker confirming form inputs and credentials were excluded. */
        final boolean formStateExcluded;

        WebCheckpoint(String sourceKey, String url, String title, Object savedState) {
            this.sourceKey = sourceKey == null ? "" : sourceKey;
            this.url = url == null ? "" : url;
            this.title = title == null ? "" : title;
            this.savedState = savedState;
            this.formStateExcluded = true;
        }

        boolean matchesSource(String currentSourceKey) {
            return Objects.equals(sourceKey, currentSourceKey == null ? "" : currentSourceKey);
        }
    }

    /** Playback checkpoint for an opted-in VideoNode or media player. */
    static final class VideoCheckpoint {
        final String source;
        final long positionMs;
        final boolean playing;
        final float rate;
        final boolean completed;

        VideoCheckpoint(String source, long positionMs, boolean playing, float rate, boolean completed) {
            this.source = source == null ? "" : source;
            this.positionMs = Math.max(0L, positionMs);
            this.playing = playing;
            this.rate = rate > 0f ? rate : 1f;
            this.completed = completed;
        }

        boolean matchesSource(String currentSource) {
            return !source.isEmpty() && Objects.equals(source, currentSource);
        }
    }

    private boolean enabled = true;
    private final LinkedHashMap<Long, WebCheckpoint> web = new LinkedHashMap<>(16, 0.75f, true);
    private final LinkedHashMap<Long, VideoCheckpoint> video = new LinkedHashMap<>(16, 0.75f, true);

    private static long key(int surfaceId, int nodeId) {
        return (((long) surfaceId) << 32) | (nodeId & 0xffffffffL);
    }

    private static int surfaceOf(long key) {
        return (int) (key >>> 32);
    }

    /** Enables or disables opt-in native state checkpointing; disabling drops all stored checkpoints immediately. */
    synchronized void setEnabled(boolean enabled) {
        this.enabled = enabled;
        if (!enabled) {
            web.clear();
            video.clear();
        }
    }

    synchronized boolean isEnabled() {
        return enabled;
    }

    synchronized boolean putWeb(int surfaceId, int nodeId, WebCheckpoint checkpoint) {
        if (!enabled || checkpoint == null) return false;
        if (web.size() >= MAX_ENTRIES) {
            Iterator<Long> it = web.keySet().iterator();
            if (it.hasNext()) {
                it.next();
                it.remove();
            }
        }
        web.put(key(surfaceId, nodeId), checkpoint);
        return true;
    }

    /** One-shot retrieval: consumes and removes the checkpoint for (surfaceId, nodeId). */
    synchronized WebCheckpoint takeWeb(int surfaceId, int nodeId) {
        if (!enabled) return null;
        return web.remove(key(surfaceId, nodeId));
    }

    synchronized boolean putVideo(int surfaceId, int nodeId, VideoCheckpoint checkpoint) {
        if (!enabled || checkpoint == null) return false;
        if (video.size() >= MAX_ENTRIES) {
            Iterator<Long> it = video.keySet().iterator();
            if (it.hasNext()) {
                it.next();
                it.remove();
            }
        }
        video.put(key(surfaceId, nodeId), checkpoint);
        return true;
    }

    /** One-shot retrieval: consumes and removes the checkpoint for (surfaceId, nodeId). */
    synchronized VideoCheckpoint takeVideo(int surfaceId, int nodeId) {
        if (!enabled) return null;
        return video.remove(key(surfaceId, nodeId));
    }

    synchronized void removeNode(int surfaceId, int nodeId) {
        long k = key(surfaceId, nodeId);
        web.remove(k);
        video.remove(k);
    }

    synchronized void clearSurface(int surfaceId) {
        removeSurfaceEntries(web, surfaceId);
        removeSurfaceEntries(video, surfaceId);
    }

    synchronized void clearAll() {
        web.clear();
        video.clear();
    }

    synchronized int size() {
        return web.size() + video.size();
    }

    private static <T> void removeSurfaceEntries(Map<Long, T> map, int surfaceId) {
        for (Iterator<Long> it = map.keySet().iterator(); it.hasNext(); ) {
            if (surfaceOf(it.next()) == surfaceId) it.remove();
        }
    }
}
