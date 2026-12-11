package dev.oneo.nsgo;

import android.app.Activity;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

/**
 * Embedded-host bridge between Google Play Billing (com.android.billingclient:billing)
 * and NSGo's core in-app purchase API.
 *
 * Standalone APKs do not bundle Google Play Billing bytecode; an embedding Gradle host
 * implements this interface against its own BillingClient dependency and registers it
 * with {@link NsgoEngine#setBillingBridge(NsgoBillingBridge)} or
 * {@link NsgoView#setBillingBridge(NsgoBillingBridge)}.
 *
 * Request methods are invoked on the main (UI) thread. Callbacks and transaction update
 * notifications may be called from any thread; only the first completion per request is
 * delivered to Go.
 */
public interface NsgoBillingBridge {
    /** The user dismissed the store sheet (core.PurchaseCancelled). */
    String ERROR_CANCELLED = "cancelled";
    /** The purchase awaits approval or external action; deliver its transaction later via TransactionUpdateListener (core.PurchasePending). */
    String ERROR_PENDING = "pending";
    /** The store refused or could not complete the request (core.PurchaseFailed). */
    String ERROR_FAILED = "failed";
    /** No unfinished transaction matches the given ID (core.PurchaseNotFound). */
    String ERROR_NOT_FOUND = "notFound";
    /** The store or operation is unavailable (core.PurchasesUnavailable). */
    String ERROR_UNAVAILABLE = "unavailable";

    // Product types matching core.ProductType.
    String PRODUCT_CONSUMABLE = "consumable";
    String PRODUCT_NON_CONSUMABLE = "nonConsumable";
    String PRODUCT_AUTO_RENEWABLE = "autoRenewable";
    String PRODUCT_NON_RENEWABLE = "nonRenewable";

    // Subscription period units matching core.PeriodUnit.
    String PERIOD_DAY = "day";
    String PERIOD_WEEK = "week";
    String PERIOD_MONTH = "month";
    String PERIOD_YEAR = "year";

    // Subscription offer payment modes matching core.OfferPaymentMode.
    String OFFER_FREE_TRIAL = "freeTrial";
    String OFFER_PAY_AS_YOU_GO = "payAsYouGo";
    String OFFER_PAY_UP_FRONT = "payUpFront";

    // Refund statuses matching core.RefundStatus.
    String REFUND_SUCCESS = "success";
    String REFUND_CANCELLED = "cancelled";

    /**
     * Installs the listener for asynchronous transaction updates (renewals, approved
     * pending purchases, purchases from other devices, revocations, and unfinished
     * purchases found at launch). Called with a non-null listener when attached to an
     * NsgoEngine, and with null when detached or when the engine is destroyed.
     */
    default void setTransactionUpdateListener(TransactionUpdateListener listener) {}

    /** Looks up products by ID and answers with those available in the store. */
    void queryProducts(List<String> productIds, ProductsCallback callback);

    /**
     * Starts a purchase flow for request.productId. activity is the currently attached
     * Activity for the requesting surface, or null if no NsgoView is attached.
     */
    void purchase(Activity activity, PurchaseRequest request, TransactionCallback callback);

    /** Returns the user's currently active entitlements (non-consumables and active subscriptions). */
    void currentEntitlements(TransactionsCallback callback);

    /**
     * Marks transactionId as delivered (acknowledges a non-consumable or subscription,
     * or consumes a consumable). Call callback.onError(ERROR_NOT_FOUND, ...) when no
     * unfinished transaction matches transactionId.
     */
    void finishTransaction(String transactionId, CompletionCallback callback);

    /** Refreshes the user's purchases from the store (Restore Purchases). */
    void syncPurchases(CompletionCallback callback);

    /** Opens the store's subscription-management UI. */
    default void manageSubscriptions(Activity activity, CompletionCallback callback) {
        callback.onError(ERROR_UNAVAILABLE, "subscription management is not implemented by the billing bridge");
    }

    /** Begins an in-app refund request for transactionId (Google Play provides no in-app refund sheet). */
    default void requestRefund(Activity activity, String transactionId, RefundCallback callback) {
        callback.onError(ERROR_UNAVAILABLE, "Google Play does not provide an in-app refund sheet");
    }

    /** Receives asynchronous transaction updates for core.Scope.OnPurchaseUpdate. */
    interface TransactionUpdateListener {
        void onTransactionUpdate(Transaction transaction);
    }

    /** Callback for {@link #queryProducts(List, ProductsCallback)}. */
    interface ProductsCallback {
        void onSuccess(List<Product> products);
        void onError(String errorCode, String message);
    }

    /** Callback for {@link #purchase(Activity, PurchaseRequest, TransactionCallback)}. */
    interface TransactionCallback {
        void onSuccess(Transaction transaction);
        void onError(String errorCode, String message);
    }

    /** Callback for {@link #currentEntitlements(TransactionsCallback)}. */
    interface TransactionsCallback {
        void onSuccess(List<Transaction> transactions);
        void onError(String errorCode, String message);
    }

    /** Callback for {@link #finishTransaction}, {@link #syncPurchases} and {@link #manageSubscriptions}. */
    interface CompletionCallback {
        void onSuccess();
        void onError(String errorCode, String message);
    }

    /** Callback for {@link #requestRefund(Activity, String, RefundCallback)}. */
    interface RefundCallback {
        void onSuccess(String refundStatus);
        void onError(String errorCode, String message);
    }

    /** Parameters for a purchase request from core.Scope.Purchase. */
    final class PurchaseRequest {
        public final String productId;
        /** Optional app-owned UUID tying the purchase to a user (Play Billing obfuscatedAccountId); empty for none. */
        public final String accountToken;
        public final int quantity;
        /** Optional promotional offer (on Play Billing, offer.id may carry an offerId or offerToken); null for none. */
        public final PromotionalOffer offer;

        public PurchaseRequest(String productId, String accountToken, int quantity, PromotionalOffer offer) {
            this.productId = productId == null ? "" : productId;
            this.accountToken = accountToken == null ? "" : accountToken;
            this.quantity = Math.max(quantity, 1);
            this.offer = offer;
        }
    }

    /** Optional promotional offer attached to a PurchaseRequest. */
    final class PromotionalOffer {
        public final String id;
        public final String keyId;
        public final String nonce;
        public final byte[] signature;
        public final long timestamp;

        public PromotionalOffer(String id, String keyId, String nonce, byte[] signature, long timestamp) {
            this.id = id == null ? "" : id;
            this.keyId = keyId == null ? "" : keyId;
            this.nonce = nonce == null ? "" : nonce;
            this.signature = signature == null ? new byte[0] : signature.clone();
            this.timestamp = timestamp;
        }
    }

    /** Subscription billing or offer period (value of unit, such as 1 month). */
    final class SubscriptionPeriod {
        public final String unit;
        public final int value;

        public SubscriptionPeriod(String unit, int value) {
            this.unit = unit == null ? "" : unit;
            this.value = value;
        }
    }

    /** Introductory or promotional offer on a subscription product. */
    final class SubscriptionOffer {
        public final String id;
        public final String displayPrice;
        public final SubscriptionPeriod period;
        public final int periodCount;
        public final String paymentMode;

        public SubscriptionOffer(String id, String displayPrice, SubscriptionPeriod period, int periodCount, String paymentMode) {
            this.id = id == null ? "" : id;
            this.displayPrice = displayPrice == null ? "" : displayPrice;
            this.period = period;
            this.periodCount = periodCount;
            this.paymentMode = paymentMode == null ? "" : paymentMode;
        }
    }

    /** Subscription metadata attached to an auto-renewable Product. */
    final class Subscription {
        /** Subscription group or Play basePlanId. */
        public final String groupId;
        public final SubscriptionPeriod period;
        public final SubscriptionOffer introductoryOffer;
        public final List<SubscriptionOffer> offers;

        public Subscription(String groupId, SubscriptionPeriod period, SubscriptionOffer introductoryOffer, List<SubscriptionOffer> offers) {
            this.groupId = groupId == null ? "" : groupId;
            this.period = period;
            this.introductoryOffer = introductoryOffer;
            this.offers = offers == null ? Collections.emptyList() : Collections.unmodifiableList(new ArrayList<>(offers));
        }
    }

    /** Store product metadata returned from {@link #queryProducts(List, ProductsCallback)}. */
    final class Product {
        public final String id;
        public final String type;
        public final String title;
        public final String description;
        public final String displayPrice;
        public final String price;
        public final String currencyCode;
        public final Subscription subscription;

        private Product(Builder b) {
            this.id = b.id;
            this.type = b.type;
            this.title = b.title;
            this.description = b.description;
            this.displayPrice = b.displayPrice;
            this.price = b.price;
            this.currencyCode = b.currencyCode;
            this.subscription = b.subscription;
        }

        public static final class Builder {
            private final String id;
            private final String type;
            private String title = "";
            private String description = "";
            private String displayPrice = "";
            private String price = "";
            private String currencyCode = "";
            private Subscription subscription;

            public Builder(String id, String type) {
                this.id = id == null ? "" : id;
                this.type = type == null ? "" : type;
            }

            public Builder title(String title) {
                this.title = title == null ? "" : title;
                return this;
            }

            public Builder description(String description) {
                this.description = description == null ? "" : description;
                return this;
            }

            public Builder displayPrice(String displayPrice) {
                this.displayPrice = displayPrice == null ? "" : displayPrice;
                return this;
            }

            public Builder price(String price) {
                this.price = price == null ? "" : price;
                return this;
            }

            public Builder currencyCode(String currencyCode) {
                this.currencyCode = currencyCode == null ? "" : currencyCode;
                return this;
            }

            public Builder subscription(Subscription subscription) {
                this.subscription = subscription;
                return this;
            }

            public Product build() {
                return new Product(this);
            }
        }
    }

    /** Recorded store purchase transaction returned to Go as core.Transaction. */
    final class Transaction {
        public final String id;
        public final String originalId;
        public final String productId;
        public final String productType;
        /** Purchase time in milliseconds since Unix epoch (0 for unset). */
        public final long purchaseDateMillis;
        /** Subscription expiration time in milliseconds since Unix epoch (0 for none). */
        public final long expirationDateMillis;
        /** Refund/revocation time in milliseconds since Unix epoch (0 for none). */
        public final long revocationDateMillis;
        public final int quantity;
        public final String accountToken;
        public final boolean familyShared;
        public final boolean upgraded;
        public final String environment;
        /** Play purchase token (or store-signed receipt) sent to the app's server for verification. */
        public final String signed;
        public final boolean verified;

        private Transaction(Builder b) {
            this.id = b.id;
            this.originalId = b.originalId;
            this.productId = b.productId;
            this.productType = b.productType;
            this.purchaseDateMillis = b.purchaseDateMillis;
            this.expirationDateMillis = b.expirationDateMillis;
            this.revocationDateMillis = b.revocationDateMillis;
            this.quantity = b.quantity;
            this.accountToken = b.accountToken;
            this.familyShared = b.familyShared;
            this.upgraded = b.upgraded;
            this.environment = b.environment;
            this.signed = b.signed;
            this.verified = b.verified;
        }

        public static final class Builder {
            private final String id;
            private final String productId;
            private final String productType;
            private String originalId = "";
            private long purchaseDateMillis;
            private long expirationDateMillis;
            private long revocationDateMillis;
            private int quantity = 1;
            private String accountToken = "";
            private boolean familyShared;
            private boolean upgraded;
            private String environment = "";
            private String signed = "";
            private boolean verified;

            public Builder(String id, String productId, String productType) {
                this.id = id == null ? "" : id;
                this.productId = productId == null ? "" : productId;
                this.productType = productType == null ? "" : productType;
            }

            public Builder originalId(String originalId) {
                this.originalId = originalId == null ? "" : originalId;
                return this;
            }

            public Builder purchaseDateMillis(long purchaseDateMillis) {
                this.purchaseDateMillis = purchaseDateMillis;
                return this;
            }

            public Builder expirationDateMillis(long expirationDateMillis) {
                this.expirationDateMillis = expirationDateMillis;
                return this;
            }

            public Builder revocationDateMillis(long revocationDateMillis) {
                this.revocationDateMillis = revocationDateMillis;
                return this;
            }

            public Builder quantity(int quantity) {
                this.quantity = quantity;
                return this;
            }

            public Builder accountToken(String accountToken) {
                this.accountToken = accountToken == null ? "" : accountToken;
                return this;
            }

            public Builder familyShared(boolean familyShared) {
                this.familyShared = familyShared;
                return this;
            }

            public Builder upgraded(boolean upgraded) {
                this.upgraded = upgraded;
                return this;
            }

            public Builder environment(String environment) {
                this.environment = environment == null ? "" : environment;
                return this;
            }

            public Builder signed(String signed) {
                this.signed = signed == null ? "" : signed;
                return this;
            }

            public Builder verified(boolean verified) {
                this.verified = verified;
                return this;
            }

            public Transaction build() {
                return new Transaction(this);
            }
        }
    }
}
