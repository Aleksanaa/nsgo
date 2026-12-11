package android.opengl;

public final class EGLSurface {
    public final int id;
    public final EGLDisplay display;
    public boolean destroyed;
    public EGLSurface(int id, EGLDisplay display) {
        this.id = id;
        this.display = display;
    }
}
