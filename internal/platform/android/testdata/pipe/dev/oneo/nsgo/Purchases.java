package dev.oneo.nsgo;

final class Purchases {
    static byte[] encodeUpdate(NsgoBillingBridge.Transaction tx) {
        return tx == null ? null : ("{\"update\":true,\"id\":\"" + tx.id + "\"}").getBytes(java.nio.charset.StandardCharsets.UTF_8);
    }
}
