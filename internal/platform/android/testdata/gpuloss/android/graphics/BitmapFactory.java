package android.graphics;

import java.io.InputStream;

public final class BitmapFactory {
    public static final class Options {
        public boolean inPremultiplied;
        public Bitmap.Config inPreferredConfig;
        public ColorSpace inPreferredColorSpace;
    }
    public static Bitmap decodeByteArray(byte[] data, int off, int len, Options opts) { return null; }
    public static Bitmap decodeStream(InputStream is, Object pad, Options opts) { return null; }
}
