package dev.oneo.nsgo;

import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.Arrays;

/** Exercises the real cache and request decoder with two display densities. */
public final class TextCacheCheck {
    private static final int OVERLAY = 7;

    public static void main(String[] args) throws Exception {
        TextCache cache = new TextCache(1);
        cache.registerSurface(OVERLAY, 2.5f);
        DataInputStream packets = new DataInputStream(System.in);
        byte[] firstPrepare = null;
        for (long id = 1; id <= 3; id++) {
            byte[] payload = new byte[packets.readInt()];
            packets.readFully(payload);
            if (id == 1) firstPrepare = payload;
            check(reply(cache.request(payload), id, Protocol.TEXT_PREPARE).read() == -1, "prepare reply");
        }

        layout(cache, 1, 31, 0);
        layout(cache, 1, 31, OVERLAY);
        TextCache.Layout first = cache.show(0, 31);
        TextCache.Layout overlay = cache.show(OVERLAY, 31);
        check(first != null && first.value.fontSize == 16 && first.value.text.equals("main"), "first surface");
        check(overlay != null && overlay.value.fontSize == 40 && overlay.value.text.equals("甲😀"), "overlay density");
        check(overlay.clip == 2 && overlay.shadow != null && overlay.shadow.x == 5, "layout decoration handoff");
        check(cache.show(OVERLAY, 31) == overlay, "repeated mount lost the shown layout");

        cache.setDensity(OVERLAY, 3);
        DataInputStream bounds = reply(request(cache, Protocol.TEXT_MEASURE, 1, OVERLAY, 20), 9, Protocol.TEXT_MEASURE);
        check(bounds.readFloat() == 20 && bounds.readFloat() == 16, "prepared density changed during measurement");
        check(lineWidth(cache, 31, OVERLAY) == 20, "shown layout density changed");
        cache.release(release(31, OVERLAY));
        check(lineWidth(cache, 31, OVERLAY) == 20, "release removed a shown layout");
        cache.hide(OVERLAY, 31);
        error(cache, Protocol.TEXT_LAYOUT_LINES, 31, OVERLAY, 0, "unknown text layout");
        check(lineWidth(cache, 31, 0) == 20, "overlay replaced the first surface's layout");

        layout(cache, 1, 33, OVERLAY);
        cache.release(release(33, OVERLAY));
        check(cache.show(OVERLAY, 33) == null, "release kept a pending layout");
        layout(cache, 1, 34, 0);
        check(cache.show(OVERLAY, 34) == null, "overlay took a scoped first-surface layout");

        layout(cache, 2, 32, null);
        TextCache.Layout legacy = cache.show(OVERLAY, 32);
        check(legacy != null && legacy.value.text.equals("legacy") && legacy.value.fontSize == 16, "legacy overlay layout");
        cache.hide(OVERLAY, 32);
        error(cache, Protocol.TEXT_CARETS, 32, null, 0, "unknown text layout");

        cache.removeSurface(OVERLAY);
        error(cache, Protocol.TEXT_MEASURE, 1, OVERLAY, 20, "unknown text surface");
        check(lineWidth(cache, 31, 0) == 20, "closing the overlay disposed first-surface text");

        verifyBatch(cache, firstPrepare);
    }

    private static void verifyBatch(TextCache cache, byte[] firstPrepare) throws IOException {
        byte[] prepBody = Arrays.copyOfRange(firstPrepare, 9, firstPrepare.length);
        // Replace prepared ID with 99.
        prepBody[0] = 0;
        prepBody[1] = 0;
        prepBody[2] = 0;
        prepBody[3] = 99;

        ByteArrayOutputStream measureOk = new ByteArrayOutputStream();
        DataOutputStream mo = new DataOutputStream(measureOk);
        mo.writeInt(99);
        mo.writeFloat(20);
        mo.writeInt(0);

        ByteArrayOutputStream measureBad = new ByteArrayOutputStream();
        DataOutputStream mb = new DataOutputStream(measureBad);
        mb.writeInt(9999);
        mb.writeFloat(20);
        mb.writeInt(0);

        ByteArrayOutputStream layOp = new ByteArrayOutputStream();
        DataOutputStream lo = new DataOutputStream(layOp);
        lo.writeInt(99);
        lo.writeInt(41);
        lo.writeFloat(20);
        lo.writeInt(0);

        ByteArrayOutputStream idOnly = new ByteArrayOutputStream();
        DataOutputStream io = new DataOutputStream(idOnly);
        io.writeInt(41);
        io.writeInt(0);

        ByteArrayOutputStream batchReq = new ByteArrayOutputStream();
        DataOutputStream out = new DataOutputStream(batchReq);
        out.writeLong(77);
        out.writeByte(Protocol.TEXT_BATCH);
        out.writeInt(6);
        writeBatchOp(out, Protocol.TEXT_PREPARE, prepBody);
        writeBatchOp(out, Protocol.TEXT_MEASURE, measureOk.toByteArray());
        writeBatchOp(out, Protocol.TEXT_MEASURE, measureBad.toByteArray());
        writeBatchOp(out, Protocol.TEXT_LAYOUT, layOp.toByteArray());
        writeBatchOp(out, Protocol.TEXT_LAYOUT_LINES, idOnly.toByteArray());
        writeBatchOp(out, Protocol.TEXT_CARETS, idOnly.toByteArray());

        DataInputStream in = reply(cache.request(batchReq.toByteArray()), 77, Protocol.TEXT_BATCH);
        check(in.readInt() == 6, "batch reply count");

        // Op 0: prepare succeeded.
        check(in.readUnsignedByte() == Protocol.TEXT_PREPARE && !in.readBoolean() && in.readInt() == 0, "batch prepare");
        // Op 1: measure succeeded with (20, 16).
        check(in.readUnsignedByte() == Protocol.TEXT_MEASURE && !in.readBoolean() && in.readInt() == 8, "batch measure header");
        check(in.readFloat() == 20 && in.readFloat() == 16, "batch measure size");
        // Op 2: unknown prepared text failed in isolation without aborting ops 3..5.
        check(in.readUnsignedByte() == Protocol.TEXT_MEASURE && in.readBoolean(), "batch isolated error");
        int errLen = in.readInt();
        byte[] errBytes = new byte[errLen];
        in.readFully(errBytes);
        DataInputStream errIn = new DataInputStream(new ByteArrayInputStream(errBytes));
        check(Protocol.readString(errIn).contains("unknown prepared text"), "batch error message");
        // Op 3: layout succeeded.
        check(in.readUnsignedByte() == Protocol.TEXT_LAYOUT && !in.readBoolean() && in.readInt() == 4, "batch layout header");
        check(in.readInt() == 0, "batch layout attachments");
        // Op 4: lines succeeded.
        check(in.readUnsignedByte() == Protocol.TEXT_LAYOUT_LINES && !in.readBoolean(), "batch lines header");
        byte[] linesBytes = new byte[in.readInt()];
        in.readFully(linesBytes);
        DataInputStream linesIn = new DataInputStream(new ByteArrayInputStream(linesBytes));
        check(linesIn.readInt() == 1 && linesIn.readInt() == 0 && linesIn.readInt() > 0 && linesIn.readFloat() == 20, "batch lines");
        // Op 5: carets succeeded.
        check(in.readUnsignedByte() == Protocol.TEXT_CARETS && !in.readBoolean(), "batch carets header");
        int caretsLen = in.readInt();
        check(caretsLen == 1 && in.readByte() == 20, "batch carets");
        check(in.read() == -1, "trailing batch reply bytes");

        // Reject invalid batch count.
        ByteArrayOutputStream badCount = new ByteArrayOutputStream();
        DataOutputStream bc = new DataOutputStream(badCount);
        bc.writeLong(78);
        bc.writeByte(Protocol.TEXT_BATCH);
        bc.writeInt(9999);
        DataInputStream badIn = new DataInputStream(new ByteArrayInputStream(cache.request(badCount.toByteArray())));
        check(badIn.readLong() == 78 && badIn.readUnsignedByte() == Protocol.TEXT_BATCH && badIn.readBoolean()
                && Protocol.readString(badIn).contains("invalid text batch count"), "invalid batch count rejected");
    }

    private static void writeBatchOp(DataOutputStream out, int kind, byte[] body) throws IOException {
        out.writeByte(kind);
        out.writeInt(body.length);
        out.write(body);
    }

    private static void layout(TextCache cache, int prepared, int layout, Integer owner) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream out = header(bytes, Protocol.TEXT_LAYOUT, prepared);
        out.writeInt(layout);
        out.writeFloat(20);
        if (owner != null) out.writeInt(owner);
        check(reply(cache.request(bytes.toByteArray()), 9, Protocol.TEXT_LAYOUT).readInt() == 0, "layout reply");
    }

    private static float lineWidth(TextCache cache, int id, Integer owner) throws IOException {
        DataInputStream in = reply(request(cache, Protocol.TEXT_LAYOUT_LINES, id, owner, 0), 9, Protocol.TEXT_LAYOUT_LINES);
        check(in.readInt() == 1 && in.readInt() == 0 && in.readInt() > 0, "line range");
        return in.readFloat();
    }

    private static byte[] request(TextCache cache, int kind, int id, Integer owner, float width) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream out = header(bytes, kind, id);
        if (kind == Protocol.TEXT_MEASURE) out.writeFloat(width);
        if (owner != null) out.writeInt(owner);
        return cache.request(bytes.toByteArray());
    }

    private static DataOutputStream header(ByteArrayOutputStream bytes, int kind, int id) throws IOException {
        DataOutputStream out = new DataOutputStream(bytes);
        out.writeLong(9);
        out.writeByte(kind);
        out.writeInt(id);
        return out;
    }

    private static byte[] release(int id, int owner) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream out = new DataOutputStream(bytes);
        out.writeInt(id);
        out.writeInt(owner);
        return bytes.toByteArray();
    }

    private static DataInputStream reply(byte[] bytes, long id, int kind) throws IOException {
        DataInputStream in = new DataInputStream(new ByteArrayInputStream(bytes));
        check(in.readLong() == id && in.readUnsignedByte() == kind, "reply ID and kind");
        if (in.readBoolean()) throw new AssertionError(Protocol.readString(in));
        return in;
    }

    private static void error(TextCache cache, int kind, int id, Integer owner, float width, String want) throws IOException {
        DataInputStream in = new DataInputStream(new ByteArrayInputStream(request(cache, kind, id, owner, width)));
        check(in.readLong() == 9 && in.readUnsignedByte() == kind && in.readBoolean()
                && Protocol.readString(in).contains(want), want);
    }

    private static void check(boolean valid, String reason) {
        if (!valid) throw new AssertionError(reason);
    }
}
