package android.opengl;

import java.util.HashSet;
import java.util.Set;

public final class EGL14 {
    public static final int EGL_DEFAULT_DISPLAY = 0;
    public static final int EGL_NONE = 0x3038;
    public static final int EGL_SUCCESS = 0x3000;
    public static final int EGL_BAD_SURFACE = 0x300D;
    public static final int EGL_CONTEXT_LOST = 0x300E;
    public static final int EGL_RENDERABLE_TYPE = 0x3040;
    public static final int EGL_SURFACE_TYPE = 0x3033;
    public static final int EGL_WINDOW_BIT = 0x0004;
    public static final int EGL_PBUFFER_BIT = 0x0001;
    public static final int EGL_RED_SIZE = 0x3024;
    public static final int EGL_GREEN_SIZE = 0x3023;
    public static final int EGL_BLUE_SIZE = 0x3022;
    public static final int EGL_ALPHA_SIZE = 0x3021;
    public static final int EGL_DEPTH_SIZE = 0x3025;
    public static final int EGL_STENCIL_SIZE = 0x3026;
    public static final int EGL_WIDTH = 0x3057;
    public static final int EGL_HEIGHT = 0x3056;
    public static final int EGL_CONTEXT_CLIENT_VERSION = 0x3098;

    public static final EGLDisplay EGL_NO_DISPLAY = new EGLDisplay(0);
    public static final EGLContext EGL_NO_CONTEXT = new EGLContext(0, null);
    public static final EGLSurface EGL_NO_SURFACE = new EGLSurface(0, null);

    private static int nextId = 1;
    private static int lastError = EGL_SUCCESS;
    private static EGLContext currentContext = EGL_NO_CONTEXT;
    private static final Set<EGLSurface> liveSurfaces = new HashSet<>();

    // Test controls & assertions.
    public static boolean injectNextMakeCurrentLost;
    public static boolean injectNextSwapBuffersLost;
    public static int undestroyedSurfacesAtTerminate;
    public static int destroySurfaceAfterTerminateErrors;
    public static int badSurfaceErrors;
    public static int swapSuccessCount;
    public static int createWindowSurfaceCount;
    public static int createPbufferSurfaceCount;
    public static int terminateCount;

    public static int eglGetError() {
        int e = lastError;
        lastError = EGL_SUCCESS;
        return e;
    }

    public static EGLDisplay eglGetDisplay(int displayId) {
        return new EGLDisplay(nextId++);
    }

    public static boolean eglInitialize(EGLDisplay display, int[] major, int majorOff, int[] minor, int minorOff) {
        if (display == null || display == EGL_NO_DISPLAY) return false;
        major[majorOff] = 1;
        minor[minorOff] = 4;
        return true;
    }

    public static boolean eglChooseConfig(EGLDisplay display, int[] attribs, int attribOff,
            EGLConfig[] configs, int configOff, int configSize, int[] numConfig, int numOff) {
        if (display == null || display.terminated) return false;
        configs[configOff] = new EGLConfig(nextId++);
        numConfig[numOff] = 1;
        return true;
    }

    public static EGLContext eglCreateContext(EGLDisplay display, EGLConfig config, EGLContext share,
            int[] attribs, int offset) {
        if (display == null || display.terminated) return EGL_NO_CONTEXT;
        return new EGLContext(nextId++, display);
    }

    public static EGLSurface eglCreateWindowSurface(EGLDisplay display, EGLConfig config, Object win,
            int[] attribs, int offset) {
        if (display == null || display.terminated) {
            lastError = EGL_BAD_SURFACE;
            return EGL_NO_SURFACE;
        }
        createWindowSurfaceCount++;
        EGLSurface s = new EGLSurface(nextId++, display);
        liveSurfaces.add(s);
        return s;
    }

    public static EGLSurface eglCreatePbufferSurface(EGLDisplay display, EGLConfig config,
            int[] attribs, int offset) {
        if (display == null || display.terminated) {
            lastError = EGL_BAD_SURFACE;
            return EGL_NO_SURFACE;
        }
        createPbufferSurfaceCount++;
        EGLSurface s = new EGLSurface(nextId++, display);
        liveSurfaces.add(s);
        return s;
    }

    public static boolean eglMakeCurrent(EGLDisplay display, EGLSurface draw, EGLSurface read, EGLContext ctx) {
        if (draw == EGL_NO_SURFACE && read == EGL_NO_SURFACE && ctx == EGL_NO_CONTEXT) {
            currentContext = EGL_NO_CONTEXT;
            lastError = EGL_SUCCESS;
            return true;
        }
        if (injectNextMakeCurrentLost) {
            injectNextMakeCurrentLost = false;
            lastError = EGL_CONTEXT_LOST;
            return false;
        }
        if (display == null || display.terminated || ctx == null || ctx.destroyed || ctx.display != display) {
            lastError = EGL_CONTEXT_LOST;
            return false;
        }
        if (draw != EGL_NO_SURFACE) {
            if (draw == null || draw.destroyed || draw.display != display || draw.display.terminated) {
                badSurfaceErrors++;
                lastError = EGL_BAD_SURFACE;
                return false;
            }
        }
        currentContext = ctx;
        lastError = EGL_SUCCESS;
        return true;
    }

    public static EGLContext eglGetCurrentContext() {
        return currentContext;
    }

    public static boolean eglSwapBuffers(EGLDisplay display, EGLSurface surface) {
        if (injectNextSwapBuffersLost) {
            injectNextSwapBuffersLost = false;
            lastError = EGL_CONTEXT_LOST;
            return false;
        }
        if (display == null || display.terminated || surface == null || surface.destroyed
                || surface.display != display || surface.display.terminated) {
            badSurfaceErrors++;
            lastError = EGL_BAD_SURFACE;
            return false;
        }
        swapSuccessCount++;
        lastError = EGL_SUCCESS;
        return true;
    }

    public static boolean eglDestroySurface(EGLDisplay display, EGLSurface surface) {
        if (display != null && display.terminated) {
            destroySurfaceAfterTerminateErrors++;
            return false;
        }
        if (surface != null) {
            surface.destroyed = true;
            liveSurfaces.remove(surface);
        }
        return true;
    }

    public static boolean eglDestroyContext(EGLDisplay display, EGLContext ctx) {
        if (ctx != null) {
            ctx.destroyed = true;
            if (currentContext == ctx) {
                currentContext = EGL_NO_CONTEXT;
            }
        }
        return true;
    }

    public static boolean eglTerminate(EGLDisplay display) {
        terminateCount++;
        if (display != null) {
            for (EGLSurface s : liveSurfaces) {
                if (s.display == display && !s.destroyed) {
                    undestroyedSurfacesAtTerminate++;
                }
            }
            display.terminated = true;
        }
        return true;
    }
}
