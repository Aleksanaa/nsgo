package android.graphics;

public final class Bitmap {
    public enum Config { ARGB_8888 }
    public int getWidth() { return 1; }
    public int getHeight() { return 1; }
    public Config getConfig() { return Config.ARGB_8888; }
    public Bitmap copy(Config c, boolean m) { return this; }
    public void recycle() {}
}
