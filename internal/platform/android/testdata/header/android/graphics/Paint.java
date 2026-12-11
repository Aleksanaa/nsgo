package android.graphics;

public class Paint {
    public static final int ANTI_ALIAS_FLAG = 1;
    public enum Style { FILL, STROKE, FILL_AND_STROKE }
    public enum Cap { BUTT, ROUND, SQUARE }
    public Paint(int flags) {}
    public void setColor(int color) {}
    public void setStyle(Style style) {}
    public void setStrokeWidth(float width) {}
    public void setStrokeCap(Cap cap) {}
}
