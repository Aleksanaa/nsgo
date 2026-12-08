package com.google.android.play.core.integrity;

import com.google.android.gms.tasks.Task;

public interface StandardIntegrityManager {
    Task<StandardIntegrityTokenProvider> prepareIntegrityToken(PrepareIntegrityTokenRequest request);

    final class PrepareIntegrityTokenRequest {
        private final long cloudProjectNumber;

        private PrepareIntegrityTokenRequest(long cloudProjectNumber) {
            this.cloudProjectNumber = cloudProjectNumber;
        }

        public long cloudProjectNumber() {
            return cloudProjectNumber;
        }

        public static Builder builder() {
            return new Builder();
        }

        public static final class Builder {
            private long cloudProjectNumber;

            public Builder setCloudProjectNumber(long n) {
                this.cloudProjectNumber = n;
                return this;
            }

            public PrepareIntegrityTokenRequest build() {
                return new PrepareIntegrityTokenRequest(cloudProjectNumber);
            }
        }
    }

    interface StandardIntegrityTokenProvider {
        Task<StandardIntegrityToken> request(StandardIntegrityTokenRequest request);
    }

    final class StandardIntegrityTokenRequest {
        private final String requestHash;

        private StandardIntegrityTokenRequest(String requestHash) {
            this.requestHash = requestHash;
        }

        public String requestHash() {
            return requestHash;
        }

        public static Builder builder() {
            return new Builder();
        }

        public static final class Builder {
            private String requestHash;

            public Builder setRequestHash(String hash) {
                this.requestHash = hash;
                return this;
            }

            public StandardIntegrityTokenRequest build() {
                return new StandardIntegrityTokenRequest(requestHash);
            }
        }
    }

    final class StandardIntegrityToken {
        private final String value;

        public StandardIntegrityToken(String value) {
            this.value = value;
        }

        public String token() {
            return value;
        }
    }
}
