package com.google.android.play.agesignals.testing;

import com.google.android.gms.tasks.Task;
import com.google.android.play.agesignals.AgeSignalsException;
import com.google.android.play.agesignals.AgeSignalsManager;
import com.google.android.play.agesignals.AgeSignalsRequest;
import com.google.android.play.agesignals.AgeSignalsResult;

/** Mirrors Play's FakeAgeSignalsManager for JVM reflection tests. */
public final class FakeAgeSignalsManager implements AgeSignalsManager {
    private AgeSignalsResult nextResult;
    private AgeSignalsException nextException;
    private boolean nextCanceled;

    public void setNextAgeSignalsResult(AgeSignalsResult result) {
        this.nextResult = result;
        this.nextException = null;
        this.nextCanceled = false;
    }

    public void setNextAgeSignalsException(AgeSignalsException exception) {
        this.nextException = exception;
        this.nextResult = null;
        this.nextCanceled = false;
    }

    public void setNextCanceled() {
        this.nextCanceled = true;
        this.nextResult = null;
        this.nextException = null;
    }

    @Override
    public Task<AgeSignalsResult> checkAgeSignals(AgeSignalsRequest request) {
        if (nextCanceled) {
            return Task.forCanceled();
        }
        if (nextException != null) {
            return Task.forException(nextException);
        }
        return Task.forResult(nextResult);
    }
}
