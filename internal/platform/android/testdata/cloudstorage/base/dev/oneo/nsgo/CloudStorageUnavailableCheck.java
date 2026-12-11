package dev.oneo.nsgo;

import android.app.Activity;
import java.nio.charset.StandardCharsets;

public final class CloudStorageUnavailableCheck {
    public static void main(String[] args) {
        CloudStorage.Reporter out = json -> System.out.println(new String(json, StandardCharsets.UTF_8));
        Activity act = new Activity();
        if (CloudStorage.isSdkPresent()) {
            throw new AssertionError("expected SDK absent");
        }
        CloudStorage.probeState(act, out);
        CloudStorage.handle(act, "{\"op\":\"get\",\"id\":1,\"key\":\"k\"}".getBytes(StandardCharsets.UTF_8), out);
        CloudStorage.handle(act, "{\"op\":\"read_file\",\"id\":2,\"name\":\"save\"}".getBytes(StandardCharsets.UTF_8), out);
        CloudStorage.handle(act, "{\"op\":\"delete_file\",\"id\":3,\"name\":\"save\"}".getBytes(StandardCharsets.UTF_8), out);
    }
}
