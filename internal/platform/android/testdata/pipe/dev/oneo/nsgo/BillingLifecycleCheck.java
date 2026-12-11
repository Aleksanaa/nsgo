package dev.oneo.nsgo;

import android.app.Activity;
import android.content.Context;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicReference;

/**
 * Verifies NsgoEngine.setBillingBridge lifecycle on the JVM:
 * - Pre-start registration buffers unsolicited updates and flushes them on start.
 * - Post-start registration notifies attached Listeners via onBillingBridgeChanged().
 * - Removing a bridge or destroying the engine detaches its update listener and drops stale callbacks.
 * - currentActivityFor resolves the surface's Activity without retaining it on the engine.
 */
public final class BillingLifecycleCheck {
    private static final class FakeBridge implements NsgoBillingBridge {
        final AtomicReference<TransactionUpdateListener> listener = new AtomicReference<>();
        final AtomicInteger detachCount = new AtomicInteger();

        @Override
        public void setTransactionUpdateListener(TransactionUpdateListener l) {
            if (l == null && listener.get() != null) {
                detachCount.incrementAndGet();
            }
            listener.set(l);
        }

        @Override public void queryProducts(List<String> productIds, ProductsCallback callback) {}
        @Override public void purchase(Activity activity, PurchaseRequest request, TransactionCallback callback) {}
        @Override public void currentEntitlements(TransactionsCallback callback) {}
        @Override public void finishTransaction(String transactionId, CompletionCallback callback) {}
        @Override public void syncPurchases(CompletionCallback callback) {}
    }

    public static void main(String[] args) throws Exception {
        NsgoEngine engine = new NsgoEngine(new Context());
        check(!engine.hasBillingBridge(), "fresh engine must not report billing bridge");

        FakeBridge first = new FakeBridge();
        engine.setBillingBridge(first);
        check(engine.hasBillingBridge(), "engine must report billing bridge after setBillingBridge");
        check(first.listener.get() != null, "setBillingBridge must install update listener");

        // Emit an unsolicited update BEFORE the engine starts: must buffer until start.
        NsgoBillingBridge.Transaction earlyTx = new NsgoBillingBridge.Transaction.Builder(
                "GPA.PRE-START", "pro", NsgoBillingBridge.PRODUCT_AUTO_RENEWABLE)
                .signed("token-pre-start")
                .build();
        NsgoBillingBridge.TransactionUpdateListener firstListener = first.listener.get();
        firstListener.onTransactionUpdate(earlyTx);

        // Attach a surface listener and simulate starting the engine's pipe.
        AtomicInteger bridgeChangedCount = new AtomicInteger();
        Activity hostActivity = new Activity();
        engine.attachSurface(0, new NsgoEngine.Listener() {
            @Override public void onMessage(int kind, byte[] payload) {}
            @Override public void onProcessEnded(IOException error) {}
            @Override public void onLog(String line) {}
            @Override public Activity currentActivity() { return hostActivity; }
            @Override public void onBillingBridgeChanged() { bridgeChangedCount.incrementAndGet(); }
        });
        check(engine.currentActivityFor(0) == hostActivity, "currentActivityFor(0) must return attached view's Activity");

        ByteArrayOutputStream toGo = new ByteArrayOutputStream();
        Field outField = NsgoEngine.class.getDeclaredField("out");
        outField.setAccessible(true);
        outField.set(engine, new java.io.DataOutputStream(toGo));

        Method flush = NsgoEngine.class.getDeclaredMethod("flushPendingPurchaseUpdates");
        flush.setAccessible(true);
        flush.invoke(engine);

        DataInputStream frames = new DataInputStream(new ByteArrayInputStream(toGo.toByteArray()));
        int kind = frames.readUnsignedByte();
        int len = frames.readInt();
        byte[] payload = new byte[len];
        frames.readFully(payload);
        check(kind == Protocol.PURCHASE_REPLY, "flushed update kind = " + kind);
        String body = new String(payload, StandardCharsets.UTF_8);
        check(body.contains("GPA.PRE-START"), "flushed update body missing tx ID: " + body);

        // Replace with a second bridge AFTER start: must detach first and notify attached surface.
        FakeBridge second = new FakeBridge();
        engine.setBillingBridge(second);
        check(first.detachCount.get() == 1, "replacing bridge must detach previous listener");
        check(second.listener.get() != null, "new bridge must receive update listener");
        check(bridgeChangedCount.get() == 1, "replacing bridge must notify attached Listener");

        // Stale callback from first bridge must be ignored (no bytes written).
        int sizeBeforeStale = toGo.size();
        firstListener.onTransactionUpdate(new NsgoBillingBridge.Transaction.Builder(
                "GPA.STALE", "pro", NsgoBillingBridge.PRODUCT_AUTO_RENEWABLE).build());
        check(toGo.size() == sizeBeforeStale, "stale bridge callback must not write to pipe");

        // Live update from second bridge writes immediately.
        second.listener.get().onTransactionUpdate(new NsgoBillingBridge.Transaction.Builder(
                "GPA.LIVE", "pro", NsgoBillingBridge.PRODUCT_AUTO_RENEWABLE).build());
        check(toGo.size() > sizeBeforeStale, "active bridge callback must write PURCHASE_REPLY");

        // Removing bridge notifies listener and clears hasBillingBridge().
        engine.setBillingBridge(null);
        check(!engine.hasBillingBridge(), "setBillingBridge(null) must clear hasBillingBridge");
        check(second.detachCount.get() == 1, "setBillingBridge(null) must detach listener");
        check(bridgeChangedCount.get() == 2, "setBillingBridge(null) must notify attached Listener");

        // Destroying engine detaches an active bridge.
        FakeBridge third = new FakeBridge();
        engine.setBillingBridge(third);
        engine.destroy();
        check(third.detachCount.get() == 1, "engine.destroy() must detach active billing bridge");
        check(!engine.hasBillingBridge(), "destroyed engine must have no billing bridge");
        // Setting a bridge on a destroyed engine is a no-op.
        FakeBridge afterDestroy = new FakeBridge();
        engine.setBillingBridge(afterDestroy);
        check(afterDestroy.listener.get() == null, "destroyed engine must not attach new billing bridge");
    }

    private static void check(boolean cond, String message) {
        if (!cond) throw new AssertionError(message);
    }
}
