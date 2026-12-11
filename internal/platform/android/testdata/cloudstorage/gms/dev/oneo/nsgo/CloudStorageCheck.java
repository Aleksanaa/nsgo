package dev.oneo.nsgo;

import android.app.Activity;
import android.util.Base64;
import com.google.android.gms.common.api.ApiException;
import com.google.android.gms.games.PlayGames;
import com.google.android.gms.games.SnapshotsClient;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import org.json.JSONObject;

public final class CloudStorageCheck {
    private static final String KV_SNAPSHOT = "__nsgo_cloud_kv__";

    private static void send(Activity act, JSONObject cmd, List<String> sink) {
        CloudStorage.handle(act, cmd.toString().getBytes(StandardCharsets.UTF_8), json -> {
            String s = new String(json, StandardCharsets.UTF_8);
            sink.add(s);
            System.out.println(s);
        });
    }

    private static String b64(String s) {
        return Base64.encodeToString(s.getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP);
    }

    private static void assertNoOpenSnapshots(SnapshotsClient client, String phase) {
        if (!client.openSnapshots.isEmpty()) {
            throw new AssertionError(phase + ": leaked " + client.openSnapshots.size() + " open snapshot(s)");
        }
    }

    public static void main(String[] args) throws Exception {
        Activity act = new Activity();
        SnapshotsClient client = new SnapshotsClient();
        PlayGames.snapshotsClient = client;
        PlayGames.signInClient.authenticated = true;
        List<String> all = new ArrayList<>();

        // Probe state
        CloudStorage.probeState(act, json -> System.out.println(new String(json, StandardCharsets.UTF_8)));

        // 1. Concurrent KV sets with deferred opens & commits must serialize cleanly without losing keys.
        client.deferOpens = true;
        client.deferCommits = true;
        int opensBefore = client.openCalls;
        send(act, new JSONObject().put("op", "set").put("id", 1).put("key", "level").put("data", b64("5")), all);
        send(act, new JSONObject().put("op", "set").put("id", 2).put("key", "coins").put("data", b64("99")), all);
        if (client.openCalls - opensBefore != 1) {
            throw new AssertionError("expected second KV set to wait in queue; openCalls=" + (client.openCalls - opensBefore));
        }
        // Complete first open -> first commit starts; second set still must not have opened yet.
        client.deferredActions.pollFirst().run();
        if (client.openCalls - opensBefore != 1) {
            throw new AssertionError("second KV set opened before first commit completed");
        }
        // Complete first commit -> second open starts; drain remaining deferred actions.
        client.drainDeferred();
        client.deferOpens = false;
        client.deferCommits = false;
        if (client.overlappingOpens != 0) {
            throw new AssertionError("overlappingOpens=" + client.overlappingOpens);
        }
        assertNoOpenSnapshots(client, "after concurrent KV sets");

        // Verify both keys persisted via get (id 3, 4) and keys (id 5).
        send(act, new JSONObject().put("op", "get").put("id", 3).put("key", "level"), all);
        send(act, new JSONObject().put("op", "get").put("id", 4).put("key", "coins"), all);
        send(act, new JSONObject().put("op", "keys").put("id", 5), all);
        assertNoOpenSnapshots(client, "after KV reads");

        // 2. Failed open during KV set/get/keys/delete must NOT treat store as empty or wipe keys.
        client.nextOpenError = new ApiException(7, "network offline");
        send(act, new JSONObject().put("op", "set").put("id", 6).put("key", "solo").put("data", b64("1")), all);
        client.nextOpenError = new ApiException(7, "network offline");
        send(act, new JSONObject().put("op", "get").put("id", 7).put("key", "level"), all);
        client.nextOpenError = new ApiException(7, "network offline");
        send(act, new JSONObject().put("op", "keys").put("id", 8), all);
        client.nextOpenError = new ApiException(4, "sign in required");
        send(act, new JSONObject().put("op", "delete").put("id", 9).put("key", "level"), all);

        // Existing keys must still be intact (id 10).
        send(act, new JSONObject().put("op", "keys").put("id", 10), all);
        assertNoOpenSnapshots(client, "after KV open errors");

        // 3. KV conflict during get (id 11), keys (id 12), and set (id 13):
        // each must emit conflict event + exactly one conflict reply, leave store untouched, and close both snapshots.
        byte[] beforeConflict = client.store.get(KV_SNAPSHOT);
        client.nextConflict = client.makeConflict(
                "kv-c1", KV_SNAPSHOT, "{\"level\":\"NQ==\"}".getBytes(StandardCharsets.UTF_8), 100L,
                "{\"level\":\"Ng==\"}".getBytes(StandardCharsets.UTF_8), 200L);
        send(act, new JSONObject().put("op", "get").put("id", 11).put("key", "level"), all);
        assertNoOpenSnapshots(client, "after KV get conflict");

        client.nextConflict = client.makeConflict(
                "kv-c2", KV_SNAPSHOT, "{\"level\":\"NQ==\"}".getBytes(StandardCharsets.UTF_8), 100L,
                "{\"level\":\"Ng==\"}".getBytes(StandardCharsets.UTF_8), 200L);
        send(act, new JSONObject().put("op", "keys").put("id", 12), all);
        assertNoOpenSnapshots(client, "after KV keys conflict");

        client.nextConflict = client.makeConflict(
                "kv-c3", KV_SNAPSHOT, "{\"level\":\"NQ==\"}".getBytes(StandardCharsets.UTF_8), 100L,
                "{\"level\":\"Ng==\"}".getBytes(StandardCharsets.UTF_8), 200L);
        send(act, new JSONObject().put("op", "set").put("id", 13).put("key", "other").put("data", b64("x")), all);
        assertNoOpenSnapshots(client, "after KV set conflict");
        if (!java.util.Arrays.equals(beforeConflict, client.store.get(KV_SNAPSHOT))) {
            throw new AssertionError("KV conflict overwrote store");
        }

        // Resolve kv-c3 (id 14): must close returned snapshot and persist chosen bytes.
        send(act, new JSONObject().put("op", "resolve").put("id", 14).put("conflictId", "kv-c3").put("data", b64("{\"level\":\"Nw==\",\"coins\":\"OTk=\"}")), all);
        assertNoOpenSnapshots(client, "after KV resolve");

        // 4. Delete KV key (existing id 15, missing id 16) closes snapshot properly.
        send(act, new JSONObject().put("op", "delete").put("id", 15).put("key", "coins"), all);
        send(act, new JSONObject().put("op", "delete").put("id", 16).put("key", "nonexistent"), all);
        assertNoOpenSnapshots(client, "after KV deletes");

        // 5. File ReadFile error mapping: missing (26570) -> not_found; network (7) -> unavailable; internal (8) -> failed.
        send(act, new JSONObject().put("op", "read_file").put("id", 20).put("name", "absent.sav"), all);
        client.nextOpenError = new ApiException(7, "offline");
        send(act, new JSONObject().put("op", "read_file").put("id", 21).put("name", "slot1.sav"), all);
        client.nextOpenError = new ApiException(8, "backend boom");
        send(act, new JSONObject().put("op", "read_file").put("id", 22).put("name", "slot1.sav"), all);

        // WriteFile + ReadFile round-trip (id 23, 24) and writeBytes throw closing snapshot (id 25).
        send(act, new JSONObject().put("op", "write_file").put("id", 23).put("name", "slot1.sav").put("data", b64("hello-save")), all);
        send(act, new JSONObject().put("op", "read_file").put("id", 24).put("name", "slot1.sav"), all);
        client.nextWriteBytesThrows = true;
        send(act, new JSONObject().put("op", "write_file").put("id", 25).put("name", "slot1.sav").put("data", b64("bad")), all);
        assertNoOpenSnapshots(client, "after file read/write");

        // 6. DeleteFile error mapping & snapshot closing:
        // missing snapshot (26570) -> ok (id 30)
        send(act, new JSONObject().put("op", "delete_file").put("id", 30).put("name", "absent.sav"), all);
        // open failure (7) -> unavailable (id 31), NOT ok!
        client.nextOpenError = new ApiException(7, "offline on open");
        send(act, new JSONObject().put("op", "delete_file").put("id", 31).put("name", "slot1.sav"), all);
        // delete task failure (7) -> unavailable (id 32), NOT ok, AND snapshot closed!
        client.nextDeleteError = new ApiException(7, "offline on delete");
        send(act, new JSONObject().put("op", "delete_file").put("id", 32).put("name", "slot1.sav"), all);
        assertNoOpenSnapshots(client, "after delete_file task failure");
        // delete task failure (8) -> failed (id 33)
        client.nextDeleteError = new ApiException(8, "server rejected delete");
        send(act, new JSONObject().put("op", "delete_file").put("id", 33).put("name", "slot1.sav"), all);
        assertNoOpenSnapshots(client, "after delete_file internal failure");
        // slot1.sav must still exist after failed deletes, then delete succeeds (id 34).
        send(act, new JSONObject().put("op", "delete_file").put("id", 34).put("name", "slot1.sav"), all);
        assertNoOpenSnapshots(client, "after delete_file success");
        // Verify slot1.sav is now gone (id 35 -> not_found).
        send(act, new JSONObject().put("op", "read_file").put("id", 35).put("name", "slot1.sav"), all);
        assertNoOpenSnapshots(client, "final");

        if (client.discardCalls == 0) {
            throw new AssertionError("expected discardAndClose to be called");
        }
        if (client.overlappingOpens != 0) {
            throw new AssertionError("expected 0 overlapping opens, got " + client.overlappingOpens);
        }
    }
}
