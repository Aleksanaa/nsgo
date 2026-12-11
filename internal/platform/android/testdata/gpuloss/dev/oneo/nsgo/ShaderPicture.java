package dev.oneo.nsgo;

final class ShaderPicture {
    static int resetCalls;
    int width, height, texture;
    static void resetGL() {
        resetCalls++;
    }
}
