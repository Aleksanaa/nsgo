package dev.oneo.nsgo;

import android.content.Context;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/** Exercises AgeSignals when com.google.android.play:age-signals is absent from the classpath. */
public final class AgeSignalsUnavailableCheck {
    private static void require(boolean cond, String message) {
        if (!cond) {
            throw new AssertionError(message);
        }
    }

    public static void main(String[] args) {
        AgeSignals.setTestManager(null);
        require(!AgeSignals.isSdkPresent(), "SDK must be reported absent without com.google.android.play:age-signals");
        Context ctx = new Context();
        List<String> out = new ArrayList<>();
        AgeSignals.handle(ctx, "{\"surface\":3,\"count\":9}".getBytes(StandardCharsets.UTF_8),
                bytes -> out.add(new String(bytes, StandardCharsets.UTF_8)));
        for (String line : out) {
            System.out.println(line);
        }
    }
}
