package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.SurfaceTexture;
import android.opengl.EGL14;
import android.opengl.GLES30;
import android.os.Handler;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

/**
 * Verifies shared EGL context-loss recovery across 2 live GpuViews + 1 live ShaderNode
 * + ShaderNode.pictureContext() pbuffer surface.
 */
public final class GpuContextLossCheck {
    private static final class Event {
        final int surfaceId;
        final int viewId;
        final int kind;
        final int generation;
        final int lostReason;

        Event(byte[] payload) throws IOException {
            DataInputStream in = new DataInputStream(new ByteArrayInputStream(payload));
            surfaceId = in.readInt();
            viewId = in.readInt();
            kind = in.readUnsignedByte();
            generation = in.readInt();
            lostReason = (kind == GpuView.EVENT_DEVICE_LOST) ? in.readUnsignedByte() : -1;
        }

        @Override
        public String toString() {
            return "Event{view=" + viewId + ", kind=" + kind + ", gen=" + generation + ", reason=" + lostReason + "}";
        }
    }

    private static byte[] encodeEmptyFrame(int surfaceId, int viewId, int gen, boolean present) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream(32);
        DataOutputStream out = new DataOutputStream(bytes);
        out.writeInt(surfaceId);
        out.writeInt(viewId);
        out.writeInt(gen);
        out.writeByte(present ? 1 : 0);
        out.writeInt(0); // opCount
        out.writeInt(0); // copyCount
        out.writeInt(0); // passCount
        return bytes.toByteArray();
    }

    private static byte[] encodeShaderSet(int progId, String source) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream(128);
        DataOutputStream out = new DataOutputStream(bytes);
        out.writeInt(progId);
        out.writeByte(ShaderNode.FILL); // role
        out.writeByte(0); // reads
        out.writeByte(0); // flags
        out.writeDouble(0.0); // margin
        out.writeByte(1); // hasProgram
        Protocol.writeString(out, source);
        out.writeInt(0); // offset count
        out.writeInt(16); // uniform block size
        out.writeInt(0); // images count
        out.writeInt(0); // lanes count
        out.writeInt(0); // bound nodes count
        out.writeInt(0); // image sources count
        return bytes.toByteArray();
    }

    private static void check(boolean cond, String msg) {
        if (!cond) {
            throw new AssertionError(msg);
        }
    }

    public static void main(String[] args) throws Exception {
        Context ctx = new Context();
        List<Event> events1 = new ArrayList<>();
        List<Event> events2 = new ArrayList<>();

        GpuView view1 = new GpuView(ctx, 1, 101, payload -> {
            try { events1.add(new Event(payload)); } catch (IOException e) { throw new RuntimeException(e); }
        });
        GpuView view2 = new GpuView(ctx, 1, 102, payload -> {
            try { events2.add(new Event(payload)); } catch (IOException e) { throw new RuntimeException(e); }
        });
        ShaderNode shader = new ShaderNode(ctx, new CanvasImages<>());

        SurfaceTexture st1 = new SurfaceTexture();
        SurfaceTexture st2 = new SurfaceTexture();
        SurfaceTexture stShader = new SurfaceTexture();

        // Mount both GpuViews and the ShaderNode on the shared EGL context.
        view1.onSurfaceTextureAvailable(st1, 64, 64);
        view2.onSurfaceTextureAvailable(st2, 64, 64);
        shader.set(new DataInputStream(new ByteArrayInputStream(encodeShaderSet(7, "void main() {}"))));
        shader.onSurfaceTextureAvailable(stShader, 32, 32);
        Handler.drain();

        check(ShaderNode.eglGeneration() == 1, "initial eglGeneration=" + ShaderNode.eglGeneration() + ", want 1");
        check(events1.size() == 1 && events1.get(0).kind == GpuView.EVENT_DEVICE_READY && events1.get(0).generation == 1,
                "view1 initial events=" + events1);
        check(events2.size() == 1 && events2.get(0).kind == GpuView.EVENT_DEVICE_READY && events2.get(0).generation == 1,
                "view2 initial events=" + events2);
        check(GLES30.linkProgramCount == 1, "expected ShaderNode program linked once, got " + GLES30.linkProgramCount);

        // Also allocate pictureSurface via pictureContext().
        int pbuffersBefore = EGL14.createPbufferSurfaceCount;
        ShaderNode.glHandler().post(() -> {
            EGL14.eglMakeCurrent(ShaderNode.eglDisplay(), EGL14.EGL_NO_SURFACE, EGL14.EGL_NO_SURFACE, EGL14.EGL_NO_CONTEXT);
            check(ShaderNode.pictureContext(), "initial pictureContext() failed");
        });
        Handler.drain();
        check(EGL14.createPbufferSurfaceCount == pbuffersBefore + 1, "expected pictureSurface created");

        // --- Scenario 1: EGL_CONTEXT_LOST on view1 during eglMakeCurrent ---
        EGL14.injectNextMakeCurrentLost = true;
        check(GpuView.dispatch(1, 101, encodeEmptyFrame(1, 101, 1, true)), "dispatch view1 failed");
        Handler.drain();

        check(EGL14.undestroyedSurfacesAtTerminate == 0,
                "EGLSurfaces leaked across eglTerminate: " + EGL14.undestroyedSurfacesAtTerminate);
        check(EGL14.destroySurfaceAfterTerminateErrors == 0,
                "eglDestroySurface called after eglTerminate: " + EGL14.destroySurfaceAfterTerminateErrors);
        check(EGL14.badSurfaceErrors == 0,
                "unexpected EGL_BAD_SURFACE errors: " + EGL14.badSurfaceErrors);
        check(ShaderNode.eglGeneration() == 2,
                "eglGeneration after loss #1 = " + ShaderNode.eglGeneration() + ", want 2");
        check(CompressedCanvasBlitter.resetCalls == 1, "CompressedCanvasBlitter.resetGL calls=" + CompressedCanvasBlitter.resetCalls);
        check(ShaderPicture.resetCalls == 1, "ShaderPicture.resetGL calls=" + ShaderPicture.resetCalls);

        // BOTH view1 AND sibling view2 must emit EVENT_DEVICE_LOST(gen=1) -> EVENT_DEVICE_READY(gen=2).
        check(events1.size() == 3, "view1 events after loss #1: " + events1);
        check(events1.get(1).kind == GpuView.EVENT_DEVICE_LOST && events1.get(1).generation == 1
                && events1.get(1).lostReason == GpuView.LOST_RESET, "view1 lost event: " + events1.get(1));
        check(events1.get(2).kind == GpuView.EVENT_DEVICE_READY && events1.get(2).generation == 2,
                "view1 ready event: " + events1.get(2));

        check(events2.size() == 3, "sibling view2 events after loss #1: " + events2);
        check(events2.get(1).kind == GpuView.EVENT_DEVICE_LOST && events2.get(1).generation == 1
                && events2.get(1).lostReason == GpuView.LOST_RESET, "view2 lost event: " + events2.get(1));
        check(events2.get(2).kind == GpuView.EVENT_DEVICE_READY && events2.get(2).generation == 2,
                "view2 ready event: " + events2.get(2));

        // Verify both views resume rendering on generation 2 with zero EGL_BAD_SURFACE errors.
        int swapsBefore = EGL14.swapSuccessCount;
        check(GpuView.dispatch(1, 101, encodeEmptyFrame(1, 101, 2, true)), "dispatch view1 gen2 failed");
        check(GpuView.dispatch(1, 102, encodeEmptyFrame(1, 102, 2, true)), "dispatch view2 gen2 failed");
        Handler.drain();
        check(EGL14.swapSuccessCount == swapsBefore + 2,
                "expected 2 successful swaps after recovery, got " + (EGL14.swapSuccessCount - swapsBefore));
        check(EGL14.badSurfaceErrors == 0, "EGL_BAD_SURFACE errors on post-recovery frames: " + EGL14.badSurfaceErrors);

        // Verify ShaderNode program was reset and re-links cleanly on the new context when drawing again.
        int linksBefore = GLES30.linkProgramCount;
        int shaderSwapsBefore = EGL14.swapSuccessCount;
        shader.draw();
        Handler.drain();
        check(GLES30.linkProgramCount == linksBefore + 1,
                "expected ShaderNode program to relink on new context, linksBefore=" + linksBefore
                        + " now=" + GLES30.linkProgramCount);
        check(EGL14.swapSuccessCount == shaderSwapsBefore + 1,
                "expected ShaderNode to swap on recreated EGLSurface");
        check(EGL14.badSurfaceErrors == 0, "EGL_BAD_SURFACE after ShaderNode draw: " + EGL14.badSurfaceErrors);

        // Verify pictureContext() allocates a fresh pbuffer on the new EGLDisplay.
        int pbuffersBefore2 = EGL14.createPbufferSurfaceCount;
        ShaderNode.glHandler().post(() -> {
            EGL14.eglMakeCurrent(ShaderNode.eglDisplay(), EGL14.EGL_NO_SURFACE, EGL14.EGL_NO_SURFACE, EGL14.EGL_NO_CONTEXT);
            check(ShaderNode.pictureContext(), "post-recovery pictureContext() failed");
        });
        Handler.drain();
        check(EGL14.createPbufferSurfaceCount == pbuffersBefore2 + 1, "expected fresh pictureSurface after recovery");
        check(EGL14.badSurfaceErrors == 0, "EGL_BAD_SURFACE after pictureContext(): " + EGL14.badSurfaceErrors);

        // --- Scenario 2: EGL_CONTEXT_LOST on view2 during eglSwapBuffers ---
        EGL14.injectNextSwapBuffersLost = true;
        check(GpuView.dispatch(1, 102, encodeEmptyFrame(1, 102, 2, true)), "dispatch view2 swap loss failed");
        Handler.drain();

        check(EGL14.undestroyedSurfacesAtTerminate == 0,
                "EGLSurfaces leaked across second eglTerminate: " + EGL14.undestroyedSurfacesAtTerminate);
        check(ShaderNode.eglGeneration() == 3,
                "eglGeneration after loss #2 = " + ShaderNode.eglGeneration() + ", want 3");
        check(events1.size() == 5 && events1.get(3).kind == GpuView.EVENT_DEVICE_LOST && events1.get(3).generation == 2
                && events1.get(4).kind == GpuView.EVENT_DEVICE_READY && events1.get(4).generation == 3,
                "view1 events after loss #2: " + events1);
        check(events2.size() == 5 && events2.get(3).kind == GpuView.EVENT_DEVICE_LOST && events2.get(3).generation == 2
                && events2.get(4).kind == GpuView.EVENT_DEVICE_READY && events2.get(4).generation == 3,
                "view2 events after loss #2: " + events2);

        // Both views render cleanly on generation 3.
        int swapsBefore3 = EGL14.swapSuccessCount;
        check(GpuView.dispatch(1, 101, encodeEmptyFrame(1, 101, 3, true)), "dispatch view1 gen3 failed");
        check(GpuView.dispatch(1, 102, encodeEmptyFrame(1, 102, 3, true)), "dispatch view2 gen3 failed");
        Handler.drain();
        check(EGL14.swapSuccessCount == swapsBefore3 + 2, "expected 2 swaps on gen3");
        check(EGL14.badSurfaceErrors == 0, "final badSurfaceErrors=" + EGL14.badSurfaceErrors);

        // Clean unmount.
        view1.destroy();
        view2.destroy();
        shader.onSurfaceTextureDestroyed(stShader);
        Handler.drain();
    }
}
