package dev.oneo.nsgo;

import android.content.Context;
import com.google.android.play.agesignals.AgeSignalsException;
import com.google.android.play.agesignals.AgeSignalsManagerFactory;
import com.google.android.play.agesignals.AgeSignalsResult;
import com.google.android.play.agesignals.testing.FakeAgeSignalsManager;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/** Exercises AgeSignals against Play Age Signals and FakeAgeSignalsManager via reflection. */
public final class AgeSignalsCheck {
    private static void require(boolean cond, String message) {
        if (!cond) {
            throw new AssertionError(message);
        }
    }

    private static void call(Context ctx, long surface, long count, List<String> out) {
        String json = "{\"surface\":" + surface + ",\"count\":" + count + "}";
        AgeSignals.handle(ctx, json.getBytes(StandardCharsets.UTF_8),
                bytes -> out.add(new String(bytes, StandardCharsets.UTF_8)));
    }

    public static void main(String[] args) {
        require(AgeSignals.isSdkPresent(), "SDK should be detected when AgeSignalsManagerFactory is on classpath");
        Context ctx = new Context();
        List<String> out = new ArrayList<>();

        // 1. Factory path: VERIFIED adult (18+).
        FakeAgeSignalsManager factoryFake = new FakeAgeSignalsManager();
        AgeSignalsManagerFactory.nextManager = factoryFake;
        factoryFake.setNextAgeSignalsResult(AgeSignalsResult.builder()
                .setUserStatus(0)
                .setAgeLower(18)
                .build());
        call(ctx, 1, 1, out);

        // 2..11. Test mode via AgeSignals.setTestManager(FakeAgeSignalsManager) across every scripted response.
        FakeAgeSignalsManager testMode = new FakeAgeSignalsManager();
        AgeSignals.setTestManager(testMode);
        try {
            // 2: SUPERVISED with lower/upper/installId.
            testMode.setNextAgeSignalsResult(AgeSignalsResult.builder()
                    .setUserStatus(1)
                    .setAgeLower(13)
                    .setAgeUpper(15)
                    .setInstallId("inst-42")
                    .build());
            call(ctx, 2, 2, out);

            // 3: SUPERVISED_APPROVAL_PENDING.
            testMode.setNextAgeSignalsResult(AgeSignalsResult.builder()
                    .setUserStatus(2)
                    .setAgeLower(10)
                    .setAgeUpper(12)
                    .build());
            call(ctx, 2, 3, out);

            // 4: SUPERVISED_APPROVAL_DENIED.
            testMode.setNextAgeSignalsResult(AgeSignalsResult.builder()
                    .setUserStatus(3)
                    .setAgeLower(13)
                    .setAgeUpper(17)
                    .build());
            call(ctx, 2, 4, out);

            // 5: UNKNOWN.
            testMode.setNextAgeSignalsResult(AgeSignalsResult.builder()
                    .setUserStatus(4)
                    .build());
            call(ctx, 2, 5, out);

            // 6: DECLARED.
            testMode.setNextAgeSignalsResult(AgeSignalsResult.builder()
                    .setUserStatus(5)
                    .setAgeLower(16)
                    .setAgeUpper(17)
                    .build());
            call(ctx, 2, 6, out);

            // 7: v0.0.4+ ageRangeSource TIER_D (verified) + lower 18.
            testMode.setNextAgeSignalsResult(AgeSignalsResult.builder()
                    .setAgeRangeSource(4)
                    .setAgeLower(18)
                    .build());
            call(ctx, 2, 7, out);

            // 8: v0.0.4+ ageRangeSource TIER_B (guardian) + significantChangeStatus PENDING.
            testMode.setNextAgeSignalsResult(AgeSignalsResult.builder()
                    .setAgeRangeSource(2)
                    .setAgeLower(13)
                    .setAgeUpper(15)
                    .setSignificantChangeStatus("PENDING")
                    .build());
            call(ctx, 2, 8, out);

            // 9: API_NOT_AVAILABLE (-1) -> unsupported.
            testMode.setNextAgeSignalsException(new AgeSignalsException(-1, "api not available"));
            call(ctx, 2, 9, out);

            // 10: PLAY_STORE_NOT_FOUND (-2) -> unsupported.
            testMode.setNextAgeSignalsException(new AgeSignalsException(-2, "play store missing"));
            call(ctx, 2, 10, out);

            // 11: NETWORK_ERROR (-3) -> failed with message.
            testMode.setNextAgeSignalsException(new AgeSignalsException(-3, "offline"));
            call(ctx, 2, 11, out);

            // 12: Canceled task -> failed.
            testMode.setNextCanceled();
            call(ctx, 2, 12, out);
        } finally {
            AgeSignals.setTestManager(null);
        }

        for (String line : out) {
            System.out.println(line);
        }
    }
}
