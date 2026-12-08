package com.google.android.gms.tasks;

import java.util.ArrayList;
import java.util.List;

public final class Task<T> {
    private boolean done;
    private boolean successful;
    private T result;
    private Exception exception;
    private final List<OnCompleteListener<T>> listeners = new ArrayList<>();

    public static <T> Task<T> success(T result) {
        Task<T> t = new Task<>();
        t.complete(result);
        return t;
    }

    public static <T> Task<T> failure(Exception ex) {
        Task<T> t = new Task<>();
        t.fail(ex);
        return t;
    }

    public static <T> Task<T> deferred() {
        return new Task<>();
    }

    public void complete(T result) {
        this.done = true;
        this.successful = true;
        this.result = result;
        flush();
    }

    public void fail(Exception ex) {
        this.done = true;
        this.successful = false;
        this.exception = ex;
        flush();
    }

    private void flush() {
        List<OnCompleteListener<T>> copy = new ArrayList<>(listeners);
        listeners.clear();
        for (OnCompleteListener<T> l : copy) {
            l.onComplete(this);
        }
    }

    public boolean isSuccessful() {
        return done && successful;
    }

    public T getResult() {
        return result;
    }

    public Exception getException() {
        return exception;
    }

    public Task<T> addOnCompleteListener(OnCompleteListener<T> listener) {
        if (done) {
            listener.onComplete(this);
        } else {
            listeners.add(listener);
        }
        return this;
    }
}
