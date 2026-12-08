package dev.oneo.nsgo;

import android.content.Context;
import android.os.Bundle;
import com.google.android.play.core.integrity.IntegrityManagerFactory;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/** Exercises Attestation against fake Play Integrity Standard API classes via reflection. */
public final class AttestationCheck {
    public static void main(String[] args) {
        Attestation.resetForTests();
        IntegrityManagerFactory.reset();

        List<String> out = new ArrayList<>();
        Attestation.Reporter reporter = bytes -> out.add(new String(bytes, StandardCharsets.UTF_8));

        // 1. SDK present, but android.play_integrity_project missing.
        Context unconfigured = new Context();
        require(Attestation.isSdkPresent(), "SDK should be present");
        require(!Attestation.isAvailable(unconfigured), "isAvailable must be false without project number");
        Attestation.handle(
                unconfigured,
                "{\"op\":\"integrityToken\",\"id\":1,\"requestHash\":\"h1\"}".getBytes(StandardCharsets.UTF_8),
                reporter);

        // 2. Configured context with 64-bit Cloud project number.
        Context ctx = new Context();
        Bundle meta = new Bundle();
        meta.putString(Attestation.META_CLOUD_PROJECT_NUMBER, "123456789012");
        ctx.pm.appInfo.metaData = meta;
        require(Attestation.isAvailable(ctx), "isAvailable must be true with SDK + project number");

        // Coalesce two concurrent requests into a single prepareIntegrityToken call.
        IntegrityManagerFactory.deferNextPrepare = true;
        Attestation.handle(
                ctx,
                "{\"op\":\"integrityToken\",\"id\":2,\"requestHash\":\"hash-a\"}".getBytes(StandardCharsets.UTF_8),
                reporter);
        Attestation.handle(
                ctx,
                "{\"op\":\"integrityToken\",\"id\":3,\"requestHash\":\"hash-b\"}".getBytes(StandardCharsets.UTF_8),
                reporter);
        require(IntegrityManagerFactory.prepareCalls == 1, "concurrent requests must coalesce prepareIntegrityToken");
        IntegrityManagerFactory.deferredPrepareTask.complete(
                IntegrityManagerFactory.makeProvider(123456789012L, 1));

        // 3. Subsequent request reuses cached provider (prepareCalls stays 1).
        Attestation.handle(
                ctx,
                "{\"op\":\"integrityToken\",\"id\":4,\"requestHash\":\"hash-c\"}".getBytes(StandardCharsets.UTF_8),
                reporter);
        require(IntegrityManagerFactory.prepareCalls == 1, "cached provider must be reused");

        // 4. REQUEST_HASH_TOO_LONG (-17) maps to invalid_input.
        Attestation.handle(
                ctx,
                "{\"op\":\"integrityToken\",\"id\":5,\"requestHash\":\"too-long\"}".getBytes(StandardCharsets.UTF_8),
                reporter);
        require(IntegrityManagerFactory.prepareCalls == 1, "invalid_input must not invalidate provider");

        // 5. INTEGRITY_TOKEN_PROVIDER_INVALID (-19) invalidates cached provider, re-prepares once, and succeeds.
        IntegrityManagerFactory.failNextProviderInvalid = true;
        Attestation.handle(
                ctx,
                "{\"op\":\"integrityToken\",\"id\":6,\"requestHash\":\"hash-after-expire\"}".getBytes(StandardCharsets.UTF_8),
                reporter);
        require(IntegrityManagerFactory.prepareCalls == 2, "expired provider must re-prepare once");

        for (String line : out) {
            System.out.println(line);
        }
    }

    private static void require(boolean cond, String msg) {
        if (!cond) throw new AssertionError(msg);
    }
}
