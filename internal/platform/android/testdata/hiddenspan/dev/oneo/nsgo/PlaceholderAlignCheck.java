package dev.oneo.nsgo;

import android.graphics.Paint;
import android.graphics.Rect;
import java.io.BufferedInputStream;
import java.io.BufferedOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

/** Exercises Text.Attachment wire decoding and Text.Placeholder.getSize vertical alignment on the JVM. */
public final class PlaceholderAlignCheck {
    private static final class MetricsPaint extends Paint {
        private final float ascent, descent;
        private final int xHeight;

        MetricsPaint(float ascent, float descent, int xHeight) {
            this.ascent = ascent;
            this.descent = descent;
            this.xHeight = xHeight;
        }

        @Override
        public FontMetrics getFontMetrics() {
            FontMetrics fm = new FontMetrics();
            fm.ascent = ascent;
            fm.descent = descent;
            fm.top = ascent;
            fm.bottom = descent;
            return fm;
        }

        @Override
        public FontMetricsInt getFontMetricsInt() {
            FontMetricsInt fm = new FontMetricsInt();
            fm.ascent = Math.round(ascent);
            fm.descent = Math.round(descent);
            fm.top = fm.ascent;
            fm.bottom = fm.descent;
            return fm;
        }

        @Override
        public void getTextBounds(String text, int start, int end, Rect bounds) {
            bounds.set(0, -xHeight, (end - start) * 10, 0);
        }
    }

    public static void main(String[] args) throws IOException {
        DataInputStream in = new DataInputStream(new BufferedInputStream(System.in));
        int cases = in.readInt();
        try (DataOutputStream out = new DataOutputStream(new BufferedOutputStream(System.out))) {
            for (int c = 0; c < cases; c++) {
                float fontAscent = in.readFloat();
                float fontDescent = in.readFloat();
                int xHeight = in.readInt();
                float density = 1f;
                // Read the exact wire format TextCache.prepare reads (minus id).
                Protocol.readString(in);
                Text.Style style = new Text.Style(in, density);
                in.readInt(); // maxLines
                List<Text.Span> spans = new ArrayList<>();
                for (int i = 0, n = in.readInt(); i < n; i++) spans.add(new Text.Span(in, density));
                List<Text.Attachment> attachments = new ArrayList<>();
                for (int i = 0, n = in.readInt(); i < n; i++) attachments.add(new Text.Attachment(in, density));
                in.readUnsignedByte(); // ellipsize
                new Text.Shadow(in, density);
                style.readDecoration(in, density);
                for (Text.Span span : spans) span.style.readDecoration(in, density);
                for (Text.Span span : spans) span.hidden = Protocol.flag(in.readUnsignedByte(), 0);
                in.readInt(); // surface ID

                Text.Attachment a = attachments.get(0);
                Text.Placeholder p = new Text.Placeholder(a.width, a.height, a.align, a.descent);
                Paint paint = new MetricsPaint(fontAscent, fontDescent, xHeight);
                Paint.FontMetricsInt fm = new Paint.FontMetricsInt();
                int width = p.getSize(paint, "\uFFFC", 0, 1, fm);

                out.writeInt(width);
                out.writeInt(p.ascent);
                out.writeInt(fm.ascent);
                out.writeInt(fm.descent);
            }
            if (in.read() != -1) throw new IOException("unread fixture data");
        }
    }
}
