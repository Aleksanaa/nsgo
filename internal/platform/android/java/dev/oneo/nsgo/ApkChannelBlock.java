package dev.oneo.nsgo;

import java.io.File;
import java.io.IOException;
import java.io.RandomAccessFile;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;

/**
 * Reads NSGo's install channel entry from an APK Signature Scheme v2 Signing
 * Block (ID 0x4e534743, "NSGC") without Android framework dependencies.
 */
final class ApkChannelBlock {
    static final int CHANNEL_BLOCK_ID = 0x4e534743;
    private static final byte[] BLOCK_MAGIC = "APK Sig Block 42".getBytes(StandardCharsets.US_ASCII);
    private static final int EOCD_SIGNATURE = 0x06054b50;
    private static final int EOCD_MIN_SIZE = 22;
    private static final int MAX_COMMENT = 0xffff;
    private static final long MAX_BLOCK_SIZE = 16L << 20;

    private ApkChannelBlock() {}

    static String read(File apkFile) throws IOException {
        if (apkFile == null || !apkFile.isFile()) return null;
        try (RandomAccessFile raf = new RandomAccessFile(apkFile, "r")) {
            long fileLen = raf.length();
            if (fileLen < EOCD_MIN_SIZE) return null;

            int tailLen = (int) Math.min(fileLen, EOCD_MIN_SIZE + MAX_COMMENT);
            byte[] tail = new byte[tailLen];
            raf.seek(fileLen - tailLen);
            raf.readFully(tail);

            int eocdPos = findEocd(tail);
            if (eocdPos < 0) return null;

            ByteBuffer tailBuf = ByteBuffer.wrap(tail).order(ByteOrder.LITTLE_ENDIAN);
            long cdOffset = Integer.toUnsignedLong(tailBuf.getInt(eocdPos + 16));
            if (cdOffset < 32 || cdOffset > fileLen) return null;

            byte[] footer = new byte[24];
            raf.seek(cdOffset - 24);
            raf.readFully(footer);
            if (!hasBlockMagic(footer)) return null;

            long footerSize = ByteBuffer.wrap(footer, 0, 8).order(ByteOrder.LITTLE_ENDIAN).getLong();
            if (footerSize < 24 || footerSize > MAX_BLOCK_SIZE) return null;

            long blockStart = cdOffset - footerSize - 8;
            if (blockStart < 0) return null;

            byte[] header = new byte[8];
            raf.seek(blockStart);
            raf.readFully(header);
            long headerSize = ByteBuffer.wrap(header).order(ByteOrder.LITTLE_ENDIAN).getLong();
            if (headerSize != footerSize) return null;

            int pairsLen = (int) (footerSize - 24);
            byte[] pairs = new byte[pairsLen];
            raf.readFully(pairs);
            ByteBuffer pairsBuf = ByteBuffer.wrap(pairs).order(ByteOrder.LITTLE_ENDIAN);

            int offset = 0;
            while (offset + 12 <= pairsLen) {
                long pairLen = pairsBuf.getLong(offset);
                offset += 8;
                if (pairLen < 4 || pairLen > pairsLen - offset) return null;
                int id = pairsBuf.getInt(offset);
                int valueLen = (int) (pairLen - 4);
                if (id == CHANNEL_BLOCK_ID) {
                    String value = new String(pairs, offset + 4, valueLen, StandardCharsets.UTF_8).trim();
                    return value.isEmpty() ? null : value;
                }
                offset += (int) pairLen;
            }
            return null;
        }
    }

    private static boolean hasBlockMagic(byte[] footer) {
        if (footer.length < 8 + BLOCK_MAGIC.length) return false;
        for (int i = 0; i < BLOCK_MAGIC.length; i++) {
            if (footer[8 + i] != BLOCK_MAGIC[i]) return false;
        }
        return true;
    }

    private static int findEocd(byte[] tail) {
        ByteBuffer buf = ByteBuffer.wrap(tail).order(ByteOrder.LITTLE_ENDIAN);
        for (int i = tail.length - EOCD_MIN_SIZE; i >= 0; i--) {
            if (buf.getInt(i) != EOCD_SIGNATURE) continue;
            int commentLen = Short.toUnsignedInt(buf.getShort(i + 20));
            if (commentLen == tail.length - i - EOCD_MIN_SIZE) return i;
        }
        return -1;
    }
}
