package android.graphics;

public final class ColorSpace {
    public enum Named { SRGB }
    public static ColorSpace get(Named n) { return new ColorSpace(); }
}
