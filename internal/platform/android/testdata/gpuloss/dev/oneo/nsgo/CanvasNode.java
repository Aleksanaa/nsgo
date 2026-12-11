package dev.oneo.nsgo;

import android.graphics.Bitmap;

final class CanvasNode {
    static final class Picture {
        Bitmap bitmap;
        CompressedCanvasBlitter.Texture compressed;
        int width() { return 1; }
        int height() { return 1; }
    }
}
