package com.google.android.play.core.integrity;

import android.content.Context;
import com.google.android.gms.tasks.Task;

public final class IntegrityManagerFactory {
    public static int prepareCalls;
    public static boolean deferNextPrepare;
    public static Task<StandardIntegrityManager.StandardIntegrityTokenProvider> deferredPrepareTask;
    public static boolean failNextProviderInvalid;

    public static void reset() {
        prepareCalls = 0;
        deferNextPrepare = false;
        deferredPrepareTask = null;
        failNextProviderInvalid = false;
    }

    public static StandardIntegrityManager createStandard(Context context) {
        return request -> {
            prepareCalls++;
            int generation = prepareCalls;
            long projectNumber = request.cloudProjectNumber();
            StandardIntegrityManager.StandardIntegrityTokenProvider provider = tokenReq -> {
                String hash = tokenReq.requestHash() == null ? "" : tokenReq.requestHash();
                if ("too-long".equals(hash)) {
                    return Task.failure(new StandardIntegrityException(-17, "request hash too long"));
                }
                if (failNextProviderInvalid && generation == 1) {
                    failNextProviderInvalid = false;
                    return Task.failure(new StandardIntegrityException(-19, "provider expired"));
                }
                return Task.success(new StandardIntegrityManager.StandardIntegrityToken(
                        "tok:" + projectNumber + ":p" + generation + ":" + hash));
            };
            if (deferNextPrepare) {
                deferNextPrepare = false;
                deferredPrepareTask = Task.deferred();
                return deferredPrepareTask;
            }
            return Task.success(provider);
        };
    }

    public static StandardIntegrityManager.StandardIntegrityTokenProvider makeProvider(long projectNumber, int generation) {
        return tokenReq -> {
            String hash = tokenReq.requestHash() == null ? "" : tokenReq.requestHash();
            if ("too-long".equals(hash)) {
                return Task.failure(new StandardIntegrityException(-17, "request hash too long"));
            }
            if (failNextProviderInvalid && generation == 1) {
                failNextProviderInvalid = false;
                return Task.failure(new StandardIntegrityException(-19, "provider expired"));
            }
            return Task.success(new StandardIntegrityManager.StandardIntegrityToken(
                    "tok:" + projectNumber + ":p" + generation + ":" + hash));
        };
    }
}
