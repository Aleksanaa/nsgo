package dev.oneo.nsgo;

import android.app.Activity;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.Arrays;
import java.util.Collections;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

/**
 * JVM harness exercising the real NsgoBillingBridge and Purchases codec against
 * requests encoded by Go's encodePurchaseRequest. Zero Play Billing imports.
 */
public final class PurchasesCheck {
    public static void main(String[] args) throws Exception {
        final Set<String> unfinished = new HashSet<>();
        final Activity surface0Activity = new Activity("main-activity");
        final Activity surface7Activity = new Activity("overlay-activity");

        NsgoBillingBridge minimalBridge = new NsgoBillingBridge() {
            @Override
            public void queryProducts(List<String> productIds, ProductsCallback callback) {
                NsgoBillingBridge.Product sub = new NsgoBillingBridge.Product.Builder("com.example.pro.monthly", PRODUCT_AUTO_RENEWABLE)
                        .title("Pro Monthly")
                        .description("Full access")
                        .displayPrice("$4.99")
                        .price("4.99")
                        .currencyCode("USD")
                        .subscription(new NsgoBillingBridge.Subscription(
                                "base-monthly",
                                new NsgoBillingBridge.SubscriptionPeriod(PERIOD_MONTH, 1),
                                new NsgoBillingBridge.SubscriptionOffer(
                                        "", "$0.00",
                                        new NsgoBillingBridge.SubscriptionPeriod(PERIOD_DAY, 7),
                                        1, OFFER_FREE_TRIAL),
                                Collections.singletonList(new NsgoBillingBridge.SubscriptionOffer(
                                        "offer-token-promo", "$2.99",
                                        new NsgoBillingBridge.SubscriptionPeriod(PERIOD_MONTH, 1),
                                        3, OFFER_PAY_AS_YOU_GO))))
                        .build();
                NsgoBillingBridge.Product coins = new NsgoBillingBridge.Product.Builder("com.example.coins.100", PRODUCT_CONSUMABLE)
                        .title("100 Coins")
                        .description("In-game currency")
                        .displayPrice("$0.99")
                        .price("0.99")
                        .currencyCode("USD")
                        .build();
                callback.onSuccess(Arrays.asList(sub, coins));
                // Duplicate callback must be ignored.
                callback.onError(ERROR_FAILED, "duplicate ignored");
            }

            @Override
            public void purchase(Activity activity, PurchaseRequest request, TransactionCallback callback) {
                if ("com.example.cancel".equals(request.productId)) {
                    callback.onError(ERROR_CANCELLED, "");
                    return;
                }
                if ("com.example.pending".equals(request.productId)) {
                    callback.onError(ERROR_PENDING, "");
                    return;
                }
                if ("com.example.fail".equals(request.productId)) {
                    callback.onError(ERROR_FAILED, "billing response 7: item already owned");
                    return;
                }
                if ("com.example.throw".equals(request.productId)) {
                    throw new IllegalStateException("bridge exploded");
                }
                if (activity == null) {
                    callback.onError(ERROR_FAILED, "missing activity");
                    return;
                }
                if (request.offer != null) {
                    if (!"offer-token-promo".equals(request.offer.id)
                            || !"key-1".equals(request.offer.keyId)
                            || request.offer.signature.length != 3
                            || request.offer.signature[0] != 1
                            || request.offer.signature[1] != 2
                            || request.offer.signature[2] != 3
                            || request.offer.timestamp != 1700000000123L) {
                        callback.onError(ERROR_FAILED, "unexpected promotional offer payload");
                        return;
                    }
                }
                String txId = "GPA.3311-2222-3333-44444";
                unfinished.add(txId);
                NsgoBillingBridge.Transaction tx = new NsgoBillingBridge.Transaction.Builder(txId, request.productId, PRODUCT_AUTO_RENEWABLE)
                        .originalId("GPA.3311-0000-0000-00001")
                        .purchaseDateMillis(1733800000000L)
                        .expirationDateMillis(1736478400000L)
                        .quantity(request.quantity)
                        .accountToken(request.accountToken)
                        .environment("Production")
                        .signed("play-purchase-token-xyz-" + activity.tag)
                        .verified(true)
                        .build();
                callback.onSuccess(tx);
                // Duplicate callback must be ignored.
                callback.onSuccess(tx);
            }

            @Override
            public void currentEntitlements(TransactionsCallback callback) {
                NsgoBillingBridge.Transaction ent = new NsgoBillingBridge.Transaction.Builder(
                        "GPA.3311-2222-3333-44444", "com.example.pro.monthly", PRODUCT_AUTO_RENEWABLE)
                        .purchaseDateMillis(1733800000000L)
                        .expirationDateMillis(1736478400000L)
                        .quantity(1)
                        .accountToken("123e4567-e89b-12d3-a456-426614174000")
                        .environment("Production")
                        .signed("play-purchase-token-entitlement")
                        .verified(true)
                        .build();
                callback.onSuccess(Collections.singletonList(ent));
            }

            @Override
            public void finishTransaction(String transactionId, CompletionCallback callback) {
                if (unfinished.remove(transactionId)) {
                    callback.onSuccess();
                } else {
                    callback.onError(ERROR_NOT_FOUND, "");
                }
            }

            @Override
            public void syncPurchases(CompletionCallback callback) {
                callback.onSuccess();
            }
        };

        NsgoBillingBridge fullBridge = new NsgoBillingBridge() {
            @Override
            public void queryProducts(List<String> productIds, ProductsCallback callback) {
                minimalBridge.queryProducts(productIds, callback);
            }

            @Override
            public void purchase(Activity activity, PurchaseRequest request, TransactionCallback callback) {
                minimalBridge.purchase(activity, request, callback);
            }

            @Override
            public void currentEntitlements(TransactionsCallback callback) {
                minimalBridge.currentEntitlements(callback);
            }

            @Override
            public void finishTransaction(String transactionId, CompletionCallback callback) {
                minimalBridge.finishTransaction(transactionId, callback);
            }

            @Override
            public void syncPurchases(CompletionCallback callback) {
                minimalBridge.syncPurchases(callback);
            }

            @Override
            public void manageSubscriptions(Activity activity, CompletionCallback callback) {
                if (activity == null) {
                    callback.onError(ERROR_FAILED, "no activity");
                    return;
                }
                callback.onSuccess();
            }

            @Override
            public void requestRefund(Activity activity, String transactionId, RefundCallback callback) {
                if ("tx-cancel".equals(transactionId)) {
                    callback.onSuccess(REFUND_CANCELLED);
                } else {
                    callback.onSuccess(REFUND_SUCCESS);
                }
            }
        };

        Purchases.ActivityProvider activities = surfaceId -> surfaceId == 7 ? surface7Activity : surface0Activity;
        Purchases.Reporter reporter = json -> System.out.println(new String(json, StandardCharsets.UTF_8));

        try (BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8))) {
            String line;
            while ((line = in.readLine()) != null) {
                line = line.trim();
                if (line.isEmpty()) continue;
                int tab = line.indexOf('\t');
                String mode = line.substring(0, tab);
                byte[] payload = line.substring(tab + 1).getBytes(StandardCharsets.UTF_8);
                NsgoBillingBridge active;
                switch (mode) {
                    case "none":
                        active = null;
                        break;
                    case "minimal":
                        active = minimalBridge;
                        break;
                    case "full":
                        active = fullBridge;
                        break;
                    default:
                        throw new IllegalArgumentException("unknown mode: " + mode);
                }
                Purchases.handle(active, activities, payload, reporter);
            }
        }

        // Also emit an unsolicited transaction update (e.g. renewal or approved pending purchase).
        NsgoBillingBridge.Transaction renewal = new NsgoBillingBridge.Transaction.Builder(
                "GPA.9999-8888-7777-66666", "com.example.pro.monthly", NsgoBillingBridge.PRODUCT_AUTO_RENEWABLE)
                .originalId("GPA.3311-0000-0000-00001")
                .purchaseDateMillis(1736478400000L)
                .expirationDateMillis(1739156800000L)
                .quantity(1)
                .accountToken("123e4567-e89b-12d3-a456-426614174000")
                .environment("Production")
                .signed("play-renewal-purchase-token-999")
                .verified(true)
                .build();
        byte[] update = Purchases.encodeUpdate(renewal);
        if (update == null) throw new AssertionError("encodeUpdate returned null");
        System.out.println(new String(update, StandardCharsets.UTF_8));
    }
}
