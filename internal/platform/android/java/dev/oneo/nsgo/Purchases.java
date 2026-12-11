package dev.oneo.nsgo;

import android.app.Activity;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Base64;
import java.util.Collections;
import java.util.List;
import java.util.concurrent.atomic.AtomicBoolean;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * Wire codec and dispatcher between Go's EXT_PURCHASE / PURCHASE_REPLY JSON messages
 * and an embedded host's {@link NsgoBillingBridge}. Contains zero Play Billing imports.
 */
final class Purchases {
    private Purchases() {}

    interface Reporter {
        void report(byte[] json);
    }

    interface ActivityProvider {
        Activity activityFor(int surfaceId);
    }

    /** Encodes an unsolicited transaction update for PURCHASE_REPLY, or null when tx is null. */
    static byte[] encodeUpdate(NsgoBillingBridge.Transaction tx) {
        if (tx == null) return null;
        try {
            JSONObject out = new JSONObject();
            out.put("update", true);
            out.put("transaction", transactionToJSON(tx));
            return out.toString().getBytes(StandardCharsets.UTF_8);
        } catch (JSONException ignored) {
            return null;
        }
    }

    /** Handles one EXT_PURCHASE JSON request from Go. */
    static void handle(NsgoBillingBridge bridge, ActivityProvider activities, byte[] payload, Reporter reporter) {
        int surface = 0;
        long count = 0;
        try {
            JSONObject cmd = new JSONObject(new String(payload, StandardCharsets.UTF_8));
            surface = cmd.optInt("surface", 0);
            count = cmd.optLong("count", 0);
            if (bridge == null) {
                replyError(reporter, surface, count, NsgoBillingBridge.ERROR_UNAVAILABLE, "");
                return;
            }
            String command = cmd.optString("command", "");
            final int replySurface = surface;
            final long replyCount = count;
            final AtomicBoolean replied = new AtomicBoolean(false);
            switch (command) {
                case "products": {
                    List<String> ids = readStringList(cmd.optJSONArray("ids"));
                    bridge.queryProducts(ids, new NsgoBillingBridge.ProductsCallback() {
                        @Override
                        public void onSuccess(List<NsgoBillingBridge.Product> products) {
                            if (!replied.compareAndSet(false, true)) return;
                            try {
                                JSONObject out = baseReply(replySurface, replyCount);
                                JSONArray arr = new JSONArray();
                                if (products != null) {
                                    for (NsgoBillingBridge.Product p : products) {
                                        if (p != null) arr.put(productToJSON(p));
                                    }
                                }
                                out.put("products", arr);
                                reporter.report(out.toString().getBytes(StandardCharsets.UTF_8));
                            } catch (Throwable t) {
                                replyError(reporter, replySurface, replyCount, NsgoBillingBridge.ERROR_FAILED, messageOf(t));
                            }
                        }

                        @Override
                        public void onError(String errorCode, String message) {
                            if (!replied.compareAndSet(false, true)) return;
                            replyError(reporter, replySurface, replyCount, normalizeError(errorCode), message);
                        }
                    });
                    return;
                }
                case "buy": {
                    String product = cmd.optString("product", "");
                    String accountToken = cmd.optString("accountToken", "");
                    int quantity = cmd.optInt("quantity", 1);
                    NsgoBillingBridge.PromotionalOffer offer = readOffer(cmd.optJSONObject("offer"));
                    Activity activity = activities != null ? activities.activityFor(surface) : null;
                    NsgoBillingBridge.PurchaseRequest request = new NsgoBillingBridge.PurchaseRequest(product, accountToken, quantity, offer);
                    bridge.purchase(activity, request, new NsgoBillingBridge.TransactionCallback() {
                        @Override
                        public void onSuccess(NsgoBillingBridge.Transaction transaction) {
                            if (!replied.compareAndSet(false, true)) return;
                            if (transaction == null) {
                                replyError(reporter, replySurface, replyCount, NsgoBillingBridge.ERROR_FAILED, "missing transaction");
                                return;
                            }
                            try {
                                JSONObject out = baseReply(replySurface, replyCount);
                                out.put("transaction", transactionToJSON(transaction));
                                reporter.report(out.toString().getBytes(StandardCharsets.UTF_8));
                            } catch (Throwable t) {
                                replyError(reporter, replySurface, replyCount, NsgoBillingBridge.ERROR_FAILED, messageOf(t));
                            }
                        }

                        @Override
                        public void onError(String errorCode, String message) {
                            if (!replied.compareAndSet(false, true)) return;
                            replyError(reporter, replySurface, replyCount, normalizeError(errorCode), message);
                        }
                    });
                    return;
                }
                case "entitlements": {
                    bridge.currentEntitlements(new NsgoBillingBridge.TransactionsCallback() {
                        @Override
                        public void onSuccess(List<NsgoBillingBridge.Transaction> transactions) {
                            if (!replied.compareAndSet(false, true)) return;
                            try {
                                JSONObject out = baseReply(replySurface, replyCount);
                                JSONArray arr = new JSONArray();
                                if (transactions != null) {
                                    for (NsgoBillingBridge.Transaction tx : transactions) {
                                        if (tx != null) arr.put(transactionToJSON(tx));
                                    }
                                }
                                out.put("transactions", arr);
                                reporter.report(out.toString().getBytes(StandardCharsets.UTF_8));
                            } catch (Throwable t) {
                                replyError(reporter, replySurface, replyCount, NsgoBillingBridge.ERROR_FAILED, messageOf(t));
                            }
                        }

                        @Override
                        public void onError(String errorCode, String message) {
                            if (!replied.compareAndSet(false, true)) return;
                            replyError(reporter, replySurface, replyCount, normalizeError(errorCode), message);
                        }
                    });
                    return;
                }
                case "finish": {
                    String transactionId = cmd.optString("transaction", "");
                    bridge.finishTransaction(transactionId, completionCallback(replied, reporter, replySurface, replyCount));
                    return;
                }
                case "sync": {
                    bridge.syncPurchases(completionCallback(replied, reporter, replySurface, replyCount));
                    return;
                }
                case "manageSubscriptions": {
                    Activity activity = activities != null ? activities.activityFor(surface) : null;
                    bridge.manageSubscriptions(activity, completionCallback(replied, reporter, replySurface, replyCount));
                    return;
                }
                case "refund": {
                    String transactionId = cmd.optString("transaction", "");
                    Activity activity = activities != null ? activities.activityFor(surface) : null;
                    bridge.requestRefund(activity, transactionId, new NsgoBillingBridge.RefundCallback() {
                        @Override
                        public void onSuccess(String refundStatus) {
                            if (!replied.compareAndSet(false, true)) return;
                            try {
                                JSONObject out = baseReply(replySurface, replyCount);
                                out.put("refundStatus", refundStatus == null || refundStatus.isEmpty()
                                        ? NsgoBillingBridge.REFUND_SUCCESS : refundStatus);
                                reporter.report(out.toString().getBytes(StandardCharsets.UTF_8));
                            } catch (Throwable t) {
                                replyError(reporter, replySurface, replyCount, NsgoBillingBridge.ERROR_FAILED, messageOf(t));
                            }
                        }

                        @Override
                        public void onError(String errorCode, String message) {
                            if (!replied.compareAndSet(false, true)) return;
                            replyError(reporter, replySurface, replyCount, normalizeError(errorCode), message);
                        }
                    });
                    return;
                }
                default:
                    replyError(reporter, surface, count, NsgoBillingBridge.ERROR_FAILED, "unknown purchase command: " + command);
            }
        } catch (Throwable t) {
            replyError(reporter, surface, count, NsgoBillingBridge.ERROR_FAILED, messageOf(t));
        }
    }

    private static NsgoBillingBridge.CompletionCallback completionCallback(
            AtomicBoolean replied, Reporter reporter, int surface, long count) {
        return new NsgoBillingBridge.CompletionCallback() {
            @Override
            public void onSuccess() {
                if (!replied.compareAndSet(false, true)) return;
                try {
                    reporter.report(baseReply(surface, count).toString().getBytes(StandardCharsets.UTF_8));
                } catch (Throwable t) {
                    replyError(reporter, surface, count, NsgoBillingBridge.ERROR_FAILED, messageOf(t));
                }
            }

            @Override
            public void onError(String errorCode, String message) {
                if (!replied.compareAndSet(false, true)) return;
                replyError(reporter, surface, count, normalizeError(errorCode), message);
            }
        };
    }

    private static JSONObject baseReply(int surface, long count) throws JSONException {
        JSONObject out = new JSONObject();
        out.put("surface", surface);
        out.put("count", count);
        return out;
    }

    private static void replyError(Reporter reporter, int surface, long count, String error, String message) {
        try {
            JSONObject out = baseReply(surface, count);
            out.put("error", normalizeError(error));
            if (message != null && !message.isEmpty()) {
                out.put("message", message);
            }
            reporter.report(out.toString().getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {}
    }

    private static String normalizeError(String error) {
        if (error == null || error.isEmpty()) {
            return NsgoBillingBridge.ERROR_FAILED;
        }
        return error;
    }

    private static String messageOf(Throwable t) {
        if (t == null) return "";
        String msg = t.getMessage();
        return msg != null && !msg.isEmpty() ? msg : t.getClass().getSimpleName();
    }

    private static List<String> readStringList(JSONArray arr) {
        if (arr == null || arr.length() == 0) {
            return Collections.emptyList();
        }
        List<String> out = new ArrayList<>(arr.length());
        for (int i = 0; i < arr.length(); i++) {
            String s = arr.optString(i, "");
            if (!s.isEmpty()) out.add(s);
        }
        return Collections.unmodifiableList(out);
    }

    private static NsgoBillingBridge.PromotionalOffer readOffer(JSONObject obj) {
        if (obj == null) return null;
        String id = obj.optString("id", "");
        String keyId = obj.optString("keyID", "");
        String nonce = obj.optString("nonce", "");
        byte[] sig = new byte[0];
        String sigB64 = obj.optString("signature", "");
        if (!sigB64.isEmpty()) {
            sig = Base64.getDecoder().decode(sigB64);
        }
        long timestamp = obj.optLong("timestamp", 0L);
        return new NsgoBillingBridge.PromotionalOffer(id, keyId, nonce, sig, timestamp);
    }

    private static JSONObject productToJSON(NsgoBillingBridge.Product p) throws JSONException {
        JSONObject out = new JSONObject();
        out.put("id", p.id);
        out.put("type", p.type);
        out.put("title", p.title);
        out.put("description", p.description);
        out.put("displayPrice", p.displayPrice);
        if (!p.price.isEmpty()) out.put("price", p.price);
        if (!p.currencyCode.isEmpty()) out.put("currencyCode", p.currencyCode);
        if (p.subscription != null) {
            out.put("subscription", subscriptionToJSON(p.subscription));
        }
        return out;
    }

    private static JSONObject subscriptionToJSON(NsgoBillingBridge.Subscription s) throws JSONException {
        JSONObject out = new JSONObject();
        if (!s.groupId.isEmpty()) out.put("groupID", s.groupId);
        if (s.period != null) {
            out.put("period", periodToJSON(s.period));
        }
        if (s.introductoryOffer != null) {
            out.put("introductoryOffer", offerToJSON(s.introductoryOffer));
        }
        if (s.offers != null && !s.offers.isEmpty()) {
            JSONArray arr = new JSONArray();
            for (NsgoBillingBridge.SubscriptionOffer o : s.offers) {
                if (o != null) arr.put(offerToJSON(o));
            }
            out.put("offers", arr);
        }
        return out;
    }

    private static JSONObject periodToJSON(NsgoBillingBridge.SubscriptionPeriod p) throws JSONException {
        JSONObject out = new JSONObject();
        out.put("unit", p.unit);
        out.put("value", p.value);
        return out;
    }

    private static JSONObject offerToJSON(NsgoBillingBridge.SubscriptionOffer o) throws JSONException {
        JSONObject out = new JSONObject();
        if (!o.id.isEmpty()) out.put("id", o.id);
        out.put("displayPrice", o.displayPrice);
        if (o.period != null) {
            out.put("period", periodToJSON(o.period));
        }
        out.put("periodCount", o.periodCount);
        out.put("paymentMode", o.paymentMode);
        return out;
    }

    private static JSONObject transactionToJSON(NsgoBillingBridge.Transaction t) throws JSONException {
        JSONObject out = new JSONObject();
        out.put("id", t.id);
        if (!t.originalId.isEmpty()) out.put("originalID", t.originalId);
        out.put("productID", t.productId);
        out.put("productType", t.productType);
        if (t.purchaseDateMillis != 0L) out.put("purchaseDate", t.purchaseDateMillis);
        if (t.expirationDateMillis != 0L) out.put("expirationDate", t.expirationDateMillis);
        if (t.revocationDateMillis != 0L) out.put("revocationDate", t.revocationDateMillis);
        if (t.quantity > 0) out.put("quantity", t.quantity);
        if (!t.accountToken.isEmpty()) out.put("accountToken", t.accountToken);
        if (t.familyShared) out.put("familyShared", true);
        if (t.upgraded) out.put("upgraded", true);
        if (!t.environment.isEmpty()) out.put("environment", t.environment);
        if (!t.signed.isEmpty()) out.put("signed", t.signed);
        if (t.verified) out.put("verified", true);
        return out;
    }
}
