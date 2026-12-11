package dev.oneo.nsgo;

/** Orders a surface's native work across detach, view replacement, and the next full tree. */
final class ViewAttachment {
    private long generation;
    private boolean attached, waiting, used;

    synchronized long attach() {
        return attach(generation + 1, false);
    }

    /**
     * Attaches using a monotonically increasing generation assigned by NsgoEngine.
     * When requireReset is true (for example, a new NsgoView attaching to an already-running
     * engine), deltas are blocked until Go sends EXT_SURFACE_RESET with the matching generation.
     */
    synchronized long attach(long assignedGeneration, boolean requireReset) {
        attached = true;
        waiting = used || requireReset;
        used = true;
        generation = assignedGeneration > generation ? assignedGeneration : generation + 1;
        return generation;
    }

    synchronized void detach() {
        detach(generation + 1);
    }

    synchronized long detach(long nextGeneration) {
        attached = false;
        waiting = true;
        generation = nextGeneration > generation ? nextGeneration : generation + 1;
        return generation;
    }

    synchronized boolean waiting() { return waiting; }

    synchronized long generation() { return generation; }

    synchronized long token() { return attached && !waiting ? generation : -1; }

    synchronized boolean permits(long token) {
        return attached && !waiting && token == generation;
    }

    synchronized boolean reset(long token) {
        if (!attached || !waiting || token != generation) return false;
        waiting = false;
        return true;
    }
}
