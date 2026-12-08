package com.google.android.play.agesignals;

import android.content.Context;

public final class AgeSignalsManagerFactory {
    public static AgeSignalsManager nextManager;

    public static AgeSignalsManager create(Context context) {
        if (context == null) {
            throw new IllegalArgumentException("null context");
        }
        return nextManager;
    }
}
