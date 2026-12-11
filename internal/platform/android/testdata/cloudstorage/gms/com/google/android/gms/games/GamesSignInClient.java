package com.google.android.gms.games;

import com.google.android.gms.tasks.Task;

public final class GamesSignInClient {
    public boolean authenticated = true;

    public Task<AuthenticationResult> isAuthenticated() {
        return Task.forResult(new AuthenticationResult(authenticated));
    }
}
