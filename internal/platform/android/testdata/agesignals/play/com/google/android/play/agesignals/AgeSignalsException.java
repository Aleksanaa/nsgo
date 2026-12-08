package com.google.android.play.agesignals;

public final class AgeSignalsException extends Exception {
    private final int errorCode;

    public AgeSignalsException(int errorCode, String message) {
        super(message);
        this.errorCode = errorCode;
    }

    public int getErrorCode() {
        return errorCode;
    }
}
