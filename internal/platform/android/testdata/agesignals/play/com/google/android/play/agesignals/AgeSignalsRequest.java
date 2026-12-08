package com.google.android.play.agesignals;

public final class AgeSignalsRequest {
    public static Builder builder() {
        return new Builder();
    }

    public static final class Builder {
        public AgeSignalsRequest build() {
            return new AgeSignalsRequest();
        }
    }
}
