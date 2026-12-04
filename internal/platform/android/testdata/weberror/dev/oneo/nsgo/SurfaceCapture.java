package dev.oneo.nsgo;

import android.view.View;
import java.util.function.BiConsumer;

/** Stands in for SurfaceCapture, which needs Android's graphics classes, so WebNode.java compiles on the JVM; the check never snapshots a page. */
final class SurfaceCapture {
    private SurfaceCapture() {}

    static void drawScrolled(View view, BiConsumer<byte[], String> done) {
        done.accept(null, "stub");
    }
}
