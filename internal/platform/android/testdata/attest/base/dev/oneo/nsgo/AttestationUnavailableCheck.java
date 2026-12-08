package dev.oneo.nsgo;

import android.content.Context;
import android.os.Bundle;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/** Exercises Attestation when com.google.android.play:integrity is absent from the classpath. */
public final class AttestationUnavailableCheck {
    public static void main(String[] args) {
        Attestation.resetForTests();
        Context ctx = new Context();
        Bundle meta = new Bundle();
        meta.putString(Attestation.META_CLOUD_PROJECT_NUMBER, "123456789012");
        ctx.pm.appInfo.metaData = meta;

        require(!Attestation.isSdkPresent(), "SDK must be absent without play:integrity");
        require(!Attestation.isAvailable(ctx), "isAvailable must be false without play:integrity");
        require(Attestation.cloudProjectNumber(ctx) == 123456789012L, "cloudProjectNumber must parse 64-bit string");

        List<String> reports = new ArrayList<>();
        Attestation.Reporter reporter = bytes -> reports.add(new String(bytes, StandardCharsets.UTF_8));
        Attestation.handle(ctx, "{\"op\":\"integrityToken\",\"id\":1,\"requestHash\":\"abc\"}".getBytes(StandardCharsets.UTF_8), reporter);
        Attestation.handle(ctx, "{\"op\":\"unknown\",\"id\":2}".getBytes(StandardCharsets.UTF_8), reporter);

        for (String line : reports) {
            System.out.println(line);
        }
    }

    private static void require(boolean cond, String msg) {
        if (!cond) throw new AssertionError(msg);
    }
}
