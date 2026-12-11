package android.util;

/** Minimal android.util.Base64 stub backed by java.util.Base64 for JVM CloudStorage tests. */
public final class Base64 {
    public static final int DEFAULT = 0;
    public static final int NO_WRAP = 2;

    private Base64() {}

    public static byte[] decode(String str, int flags) {
        if (str == null || str.isEmpty()) {
            return new byte[0];
        }
        return java.util.Base64.getMimeDecoder().decode(str);
    }

    public static String encodeToString(byte[] input, int flags) {
        if (input == null) {
            return "";
        }
        return java.util.Base64.getEncoder().encodeToString(input);
    }
}
