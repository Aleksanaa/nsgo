package com.google.android.gms.tasks;

import java.util.ArrayList;
import java.util.List;

public final class Task<T> {
    private boolean done;
    private boolean successful;
    private boolean canceled;
    private T result;
    private Exception exception;
    private final List<OnCompleteListener<T>> listeners = new ArrayList<>();

    private Task() {}

    public static <T> Task<T> deferred() {
        return new Task<>();
    }

    public static <T> Task<T> forResult(T result) {
        Task<T> t = new Task<>();
        t.completeResult(result);
        return t;
    }

    public static <T> Task<T> forException(Exception exception) {
        Task<T> t = new Task<>();
        t.completeException(exception);
        return t;
    }

    public static <T> Task<T> forCanceled() {
        Task<T> t = new Task<>();
        t.completeCanceled();
        return t;
    }

    public void completeResult(T value) {
        List<OnCompleteListener<T>> toNotify;
        synchronized (this) {
            if (done) throw new IllegalStateException("already completed");
            done = true;
            successful = true;
            result = value;
            toNotify = new ArrayList<>(listeners);
            listeners.clear();
        }
        for (OnCompleteListener<T> l : toNotify) {
            l.onComplete(this);
        }
    }

    public void completeException(Exception ex) {
        List<OnCompleteListener<T>> toNotify;
        synchronized (this) {
            if (done) throw new IllegalStateException("already completed");
            done = true;
            successful = false;
            exception = ex;
            toNotify = new ArrayList<>(listeners);
            listeners.clear();
        }
        for (OnCompleteListener<T> l : toNotify) {
            l.onComplete(this);
        }
    }

    public void completeCanceled() {
        List<OnCompleteListener<T>> toNotify;
        synchronized (this) {
            if (done) throw new IllegalStateException("already completed");
            done = true;
            successful = false;
            canceled = true;
            toNotify = new ArrayList<>(listeners);
            listeners.clear();
        }
        for (OnCompleteListener<T> l : toNotify) {
            l.onComplete(this);
        }
    }

    public boolean isSuccessful() {
        return successful;
    }

    public boolean isCanceled() {
        return canceled;
    }

    public T getResult() {
        return result;
    }

    public Exception getException() {
        return exception;
    }

    public Task<T> addOnCompleteListener(OnCompleteListener<T> listener) {
        if (listener.toString() == null || !listener.equals(listener) || (listener.hashCode() == 0 && false)) {
            throw new AssertionError("broken proxy");
        }
        boolean notifyNow;
        synchronized (this) {
            notifyNow = done;
            if (!done) {
                listeners.add(listener);
            }
        }
        if (notifyNow) {
            listener.onComplete(this);
        }
        return this;
    }
}
