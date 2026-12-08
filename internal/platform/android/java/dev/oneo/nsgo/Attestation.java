package dev.oneo.nsgo;

import android.content.Context;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.os.Bundle;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import org.json.JSONObject;

/**
 * Reflection bridge for Google Play Integrity's Standard Integrity API, backing
 * package attest on Android without adding a compile-time Play Integrity
 * dependency to the NSGo runtime. When com.google.android.play:integrity is not
 * on the classpath or android.play_integrity_project is unset in nsgo.yaml,
 * Protocol.CAP_ATTEST stays clear and requests answer "unavailable" cleanly.
 */
final class Attestation {
    private Attestation() {}

    interface Reporter {
        void report(byte[] json);
    }

    static final String META_CLOUD_PROJECT_NUMBER = "dev.oneo.nsgo.play_integrity_project";

    private static final String INTEGRITY_MANAGER_FACTORY_CLASS =
            "com.google.android.play.core.integrity.IntegrityManagerFactory";
    private static final String STANDARD_INTEGRITY_MANAGER_CLASS =
            "com.google.android.play.core.integrity.StandardIntegrityManager";
    private static final String PREPARE_REQUEST_CLASS =
            "com.google.android.play.core.integrity.StandardIntegrityManager$PrepareIntegrityTokenRequest";
    private static final String PREPARE_REQUEST_BUILDER_CLASS =
            "com.google.android.play.core.integrity.StandardIntegrityManager$PrepareIntegrityTokenRequest$Builder";
    private static final String TOKEN_PROVIDER_CLASS =
            "com.google.android.play.core.integrity.StandardIntegrityManager$StandardIntegrityTokenProvider";
    private static final String TOKEN_REQUEST_CLASS =
            "com.google.android.play.core.integrity.StandardIntegrityManager$StandardIntegrityTokenRequest";
    private static final String TOKEN_REQUEST_BUILDER_CLASS =
            "com.google.android.play.core.integrity.StandardIntegrityManager$StandardIntegrityTokenRequest$Builder";
    private static final String TOKEN_RESPONSE_CLASS =
            "com.google.android.play.core.integrity.StandardIntegrityManager$StandardIntegrityToken";
    private static final String TASK_CLASS = "com.google.android.gms.tasks.Task";
    private static final String ON_COMPLETE_LISTENER_CLASS =
            "com.google.android.gms.tasks.OnCompleteListener";

    // StandardIntegrityErrorCode values from com.google.android.play:integrity.
    private static final int ERROR_REQUEST_HASH_TOO_LONG = -17;
    private static final int ERROR_INTEGRITY_TOKEN_PROVIDER_INVALID = -19;

    private static final Object LOCK = new Object();
    private static Object cachedProvider;
    private static long cachedProjectNumber;
    private static boolean preparing;
    private static final List<PendingRequest> waiting = new ArrayList<>();

    private static final class PendingRequest {
        final Context context;
        final long id;
        final String requestHash;
        final Reporter reporter;
        final boolean allowRetry;

        PendingRequest(Context context, long id, String requestHash, Reporter reporter, boolean allowRetry) {
            this.context = context;
            this.id = id;
            this.requestHash = requestHash;
            this.reporter = reporter;
            this.allowRetry = allowRetry;
        }
    }

    /** Clears cached token provider state; intended for unit tests. */
    static void resetForTests() {
        synchronized (LOCK) {
            cachedProvider = null;
            cachedProjectNumber = 0;
            preparing = false;
            waiting.clear();
        }
    }

    /** Reports whether Google Play Integrity's Standard API classes are on the classpath. */
    static boolean isSdkPresent() {
        try {
            Class.forName(INTEGRITY_MANAGER_FACTORY_CLASS);
            Class.forName(PREPARE_REQUEST_CLASS);
            Class.forName(TOKEN_REQUEST_CLASS);
            return true;
        } catch (Throwable ignored) {
            return false;
        }
    }

    /** Reads the Google Cloud project number written from nsgo.yaml's android.play_integrity_project. */
    static long cloudProjectNumber(Context context) {
        if (context == null) return 0;
        try {
            PackageManager pm = context.getPackageManager();
            if (pm == null) return 0;
            ApplicationInfo info = pm.getApplicationInfo(context.getPackageName(), PackageManager.GET_META_DATA);
            Bundle meta = info == null ? null : info.metaData;
            if (meta == null) return 0;
            Object raw = meta.get(META_CLOUD_PROJECT_NUMBER);
            if (raw instanceof Number) {
                long n = ((Number) raw).longValue();
                return n > 0 ? n : 0;
            }
            if (raw instanceof String) {
                String s = ((String) raw).trim();
                if (!s.isEmpty()) {
                    long n = Long.parseLong(s);
                    return n > 0 ? n : 0;
                }
            }
        } catch (Throwable ignored) {}
        return 0;
    }

    /** Reports whether Play Integrity is both on the classpath and configured with a Cloud project number. */
    static boolean isAvailable(Context context) {
        return isSdkPresent() && cloudProjectNumber(context) > 0;
    }

    /** Dispatches one EXT_ATTEST JSON command from package attest. */
    static void handle(Context context, byte[] payload, Reporter reporter) {
        long id = 0;
        try {
            JSONObject cmd = new JSONObject(new String(payload, StandardCharsets.UTF_8));
            id = cmd.optLong("id");
            String op = cmd.optString("op");
            if (!"integrityToken".equals(op)) {
                if (id != 0) replyError(reporter, id, "unsupported", "unsupported op: " + op);
                return;
            }
            if (context == null || !isSdkPresent()) {
                if (id != 0) replyError(reporter, id, "unavailable", "Play Integrity SDK is not packaged");
                return;
            }
            long projectNumber = cloudProjectNumber(context);
            if (projectNumber <= 0) {
                if (id != 0) {
                    replyError(reporter, id, "unavailable", "android.play_integrity_project is not configured");
                }
                return;
            }
            String requestHash = cmd.optString("requestHash", "");
            Context appContext = context.getApplicationContext();
            Context ctx = appContext != null ? appContext : context;
            enqueueRequest(new PendingRequest(ctx, id, requestHash, reporter, true), projectNumber);
        } catch (Throwable t) {
            if (id != 0) {
                replyError(reporter, id, errorCodeFor(t), messageOf(t));
            }
        }
    }

    private static void enqueueRequest(PendingRequest req, long projectNumber) {
        Object provider = null;
        boolean startPrepare = false;
        synchronized (LOCK) {
            if (cachedProvider != null && cachedProjectNumber == projectNumber) {
                provider = cachedProvider;
            } else {
                waiting.add(req);
                if (!preparing) {
                    preparing = true;
                    startPrepare = true;
                }
            }
        }
        if (provider != null) {
            requestWithProvider(provider, projectNumber, req);
        } else if (startPrepare) {
            prepareProvider(req.context, projectNumber);
        }
    }

    private static void prepareProvider(Context context, long projectNumber) {
        try {
            Class<?> factory = Class.forName(INTEGRITY_MANAGER_FACTORY_CLASS);
            Object manager = factory.getMethod("createStandard", Context.class).invoke(null, context);
            if (manager == null) {
                failWaiting("unavailable", "StandardIntegrityManager is unavailable");
                return;
            }
            Class<?> managerClass = Class.forName(STANDARD_INTEGRITY_MANAGER_CLASS);
            Class<?> prepareReqClass = Class.forName(PREPARE_REQUEST_CLASS);
            Class<?> prepareBuilderClass = Class.forName(PREPARE_REQUEST_BUILDER_CLASS);
            Object builder = prepareReqClass.getMethod("builder").invoke(null);
            builder = prepareBuilderClass.getMethod("setCloudProjectNumber", long.class).invoke(builder, projectNumber);
            Object prepareReq = prepareBuilderClass.getMethod("build").invoke(builder);
            Object task = managerClass
                    .getMethod("prepareIntegrityToken", prepareReqClass)
                    .invoke(manager, prepareReq);
            addCompleteListener(task, completed -> {
                try {
                    if (!isTaskSuccessful(completed)) {
                        Throwable ex = taskException(completed);
                        failWaiting(errorCodeFor(ex), messageOf(ex));
                        return;
                    }
                    Object provider = taskResult(completed);
                    if (provider == null) {
                        failWaiting("unavailable", "Play Integrity returned null token provider");
                        return;
                    }
                    List<PendingRequest> ready;
                    synchronized (LOCK) {
                        cachedProvider = provider;
                        cachedProjectNumber = projectNumber;
                        preparing = false;
                        ready = new ArrayList<>(waiting);
                        waiting.clear();
                    }
                    for (PendingRequest r : ready) {
                        requestWithProvider(provider, projectNumber, r);
                    }
                } catch (Throwable t) {
                    failWaiting(errorCodeFor(t), messageOf(t));
                }
            });
        } catch (Throwable t) {
            failWaiting(errorCodeFor(t), messageOf(t));
        }
    }

    private static void failWaiting(String code, String detail) {
        List<PendingRequest> failed;
        synchronized (LOCK) {
            cachedProvider = null;
            cachedProjectNumber = 0;
            preparing = false;
            failed = new ArrayList<>(waiting);
            waiting.clear();
        }
        for (PendingRequest r : failed) {
            if (r.id != 0) {
                replyError(r.reporter, r.id, code, detail);
            }
        }
    }

    private static void requestWithProvider(Object provider, long projectNumber, PendingRequest req) {
        try {
            Class<?> providerClass = Class.forName(TOKEN_PROVIDER_CLASS);
            Class<?> tokenReqClass = Class.forName(TOKEN_REQUEST_CLASS);
            Class<?> tokenBuilderClass = Class.forName(TOKEN_REQUEST_BUILDER_CLASS);
            Class<?> tokenResponseClass = Class.forName(TOKEN_RESPONSE_CLASS);
            Object builder = tokenReqClass.getMethod("builder").invoke(null);
            if (req.requestHash != null && !req.requestHash.isEmpty()) {
                builder = tokenBuilderClass.getMethod("setRequestHash", String.class).invoke(builder, req.requestHash);
            }
            Object tokenReq = tokenBuilderClass.getMethod("build").invoke(builder);
            Object task = providerClass.getMethod("request", tokenReqClass).invoke(provider, tokenReq);
            addCompleteListener(task, completed -> {
                try {
                    if (!isTaskSuccessful(completed)) {
                        Throwable ex = taskException(completed);
                        Integer errCode = integrityErrorCodeOf(ex);
                        if (errCode != null && errCode == ERROR_INTEGRITY_TOKEN_PROVIDER_INVALID && req.allowRetry) {
                            synchronized (LOCK) {
                                if (cachedProvider == provider) {
                                    cachedProvider = null;
                                    cachedProjectNumber = 0;
                                }
                            }
                            enqueueRequest(
                                    new PendingRequest(req.context, req.id, req.requestHash, req.reporter, false),
                                    projectNumber);
                            return;
                        }
                        if (req.id != 0) {
                            replyError(req.reporter, req.id, errorCodeFor(ex), messageOf(ex));
                        }
                        return;
                    }
                    Object response = taskResult(completed);
                    String token = response == null ? null : (String) tokenResponseClass.getMethod("token").invoke(response);
                    if (token == null || token.isEmpty()) {
                        if (req.id != 0) replyError(req.reporter, req.id, "unavailable", "empty Play Integrity token");
                        return;
                    }
                    replyToken(req.reporter, req.id, token);
                } catch (Throwable t) {
                    if (req.id != 0) replyError(req.reporter, req.id, errorCodeFor(t), messageOf(t));
                }
            });
        } catch (Throwable t) {
            if (req.id != 0) replyError(req.reporter, req.id, errorCodeFor(t), messageOf(t));
        }
    }

    private static boolean isTaskSuccessful(Object task) throws Exception {
        return task != null && Boolean.TRUE.equals(Class.forName(TASK_CLASS).getMethod("isSuccessful").invoke(task));
    }

    private static Object taskResult(Object task) throws Exception {
        return Class.forName(TASK_CLASS).getMethod("getResult").invoke(task);
    }

    private static Throwable taskException(Object task) {
        if (task == null) return null;
        try {
            Object ex = Class.forName(TASK_CLASS).getMethod("getException").invoke(task);
            return ex instanceof Throwable ? (Throwable) ex : null;
        } catch (Throwable ignored) {
            return null;
        }
    }

    private static Integer integrityErrorCodeOf(Throwable error) {
        Throwable cause = unwrap(error);
        if (cause == null) return null;
        for (String name : new String[] {"getErrorCode", "getStatusCode"}) {
            try {
                Method m = cause.getClass().getMethod(name);
                Object v = m.invoke(cause);
                if (v instanceof Number) return ((Number) v).intValue();
            } catch (Throwable ignored) {}
        }
        return null;
    }

    private static String errorCodeFor(Throwable error) {
        Integer code = integrityErrorCodeOf(error);
        if (code != null && code == ERROR_REQUEST_HASH_TOO_LONG) {
            return "invalid_input";
        }
        return "unavailable";
    }

    private static Throwable unwrap(Throwable error) {
        while (error instanceof InvocationTargetException && error.getCause() != null) {
            error = error.getCause();
        }
        return error;
    }

    private static String messageOf(Throwable error) {
        Throwable cause = unwrap(error);
        if (cause == null) return "";
        String msg = cause.getMessage();
        return msg != null && !msg.isEmpty() ? msg : cause.toString();
    }

    private interface TaskCallback {
        void onComplete(Object task);
    }

    private static void addCompleteListener(Object task, TaskCallback cb) throws Exception {
        Class<?> listenerClass = Class.forName(ON_COMPLETE_LISTENER_CLASS);
        Object proxy = Proxy.newProxyInstance(
                listenerClass.getClassLoader(),
                new Class<?>[] {listenerClass},
                (p, method, args) -> {
                    switch (method.getName()) {
                        case "hashCode":
                            return System.identityHashCode(p);
                        case "equals":
                            return args != null && args.length == 1 && p == args[0];
                        case "toString":
                            return "NsgoAttestationListener";
                        case "onComplete":
                            if (args != null && args.length == 1) {
                                cb.onComplete(args[0]);
                            }
                            return null;
                        default:
                            return null;
                    }
                });
        Class.forName(TASK_CLASS).getMethod("addOnCompleteListener", listenerClass).invoke(task, proxy);
    }

    private static void replyToken(Reporter reporter, long id, String token) {
        try {
            JSONObject r = new JSONObject();
            r.put("type", "token");
            r.put("id", id);
            r.put("token", token);
            reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {}
    }

    private static void replyError(Reporter reporter, long id, String code, String detail) {
        try {
            JSONObject r = new JSONObject();
            r.put("type", "token");
            r.put("id", id);
            r.put("error", code);
            if (detail != null && !detail.isEmpty()) r.put("detail", detail);
            reporter.report(r.toString().getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {}
    }
}
