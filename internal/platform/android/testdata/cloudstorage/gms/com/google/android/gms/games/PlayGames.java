package com.google.android.gms.games;

import android.app.Activity;

public final class PlayGames {
    public static GamesSignInClient signInClient = new GamesSignInClient();
    public static SnapshotsClient snapshotsClient = new SnapshotsClient();

    private PlayGames() {}

    public static GamesSignInClient getGamesSignInClient(Activity activity) {
        return signInClient;
    }

    public static SnapshotsClient getSnapshotsClient(Activity activity) {
        return snapshotsClient;
    }
}
