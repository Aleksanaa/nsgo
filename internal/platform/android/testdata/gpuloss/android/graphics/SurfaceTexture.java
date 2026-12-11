package android.graphics;

public final class SurfaceTexture {
    public boolean released;
    public void release() { released = true; }
}
