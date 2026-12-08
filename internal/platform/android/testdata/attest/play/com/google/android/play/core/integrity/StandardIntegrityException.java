package com.google.android.play.core.integrity;

public final class StandardIntegrityException extends Exception {
    private final int errorCode;

    public StandardIntegrityException(int errorCode, String message) {
        super(message);
        this.errorCode = errorCode;
    }

    public int getErrorCode() {
        return errorCode;
    }
}
