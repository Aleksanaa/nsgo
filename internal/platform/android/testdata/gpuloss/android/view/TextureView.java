package android.view;

import android.content.Context;
import android.graphics.SurfaceTexture;

public class TextureView {
    public static final int IMPORTANT_FOR_ACCESSIBILITY_NO = 2;

    public interface SurfaceTextureListener {
        void onSurfaceTextureAvailable(SurfaceTexture surface, int width, int height);
        void onSurfaceTextureSizeChanged(SurfaceTexture surface, int width, int height);
        boolean onSurfaceTextureDestroyed(SurfaceTexture surface);
        void onSurfaceTextureUpdated(SurfaceTexture surface);
    }

    private final Context context;
    public int testWidth = 16;
    public int testHeight = 16;

    public TextureView(Context context) { this.context = context; }
    public Context getContext() { return context; }
    public void setOpaque(boolean opaque) {}
    public void setImportantForAccessibility(int mode) {}
    public void setSurfaceTextureListener(SurfaceTextureListener l) {}
    public int getWidth() { return testWidth; }
    public int getHeight() { return testHeight; }
    public boolean post(Runnable r) { r.run(); return true; }
}
