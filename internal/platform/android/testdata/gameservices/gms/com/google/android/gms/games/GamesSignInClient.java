package com.google.android.gms.games;

import com.google.android.gms.tasks.Task;
import java.util.ArrayList;
import java.util.List;

public final class GamesSignInClient {
    public Task<AuthenticationResult> isAuthenticatedTask = Task.forResult(new AuthenticationResult(false));
    public Task<AuthenticationResult> signInTask = Task.forResult(new AuthenticationResult(true));
    public Task<String> serverSideAccessTask = Task.forResult("4/auth-code-default");
    public int isAuthenticatedCalls;
    public int signInCalls;
    public final List<String> serverSideAccessCalls = new ArrayList<>();

    public Task<AuthenticationResult> isAuthenticated() {
        isAuthenticatedCalls++;
        return isAuthenticatedTask;
    }

    public Task<AuthenticationResult> signIn() {
        signInCalls++;
        return signInTask;
    }

    public Task<String> requestServerSideAccess(String serverClientId, boolean forceRefreshToken) {
        serverSideAccessCalls.add(serverClientId + ":" + forceRefreshToken);
        return serverSideAccessTask;
    }
}
