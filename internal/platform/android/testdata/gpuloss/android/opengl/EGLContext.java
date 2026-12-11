package android.opengl;

public final class EGLContext {
    public final int id;
    public final EGLDisplay display;
    public boolean destroyed;
    public EGLContext(int id, EGLDisplay display) {
        this.id = id;
        this.display = display;
    }
}
