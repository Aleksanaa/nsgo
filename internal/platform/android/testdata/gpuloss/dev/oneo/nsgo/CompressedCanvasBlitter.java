package dev.oneo.nsgo;

final class CompressedCanvasBlitter {
    static int resetCalls;
    static final class Texture {
        int glId;
    }
    static void resetGL() {
        resetCalls++;
    }
}
