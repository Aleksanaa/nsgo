package dev.oneo.nsgo;

import android.content.Context;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.nio.charset.StandardCharsets;
import org.json.JSONObject;

/**
 * Reflection bridge for Google Play Age Signals API (com.google.android.play:age-signals),
 * backing core.RequestAgeRange on Android without adding a compile-time Play dependency to
 * the NSGo runtime. When the library is absent from the classpath (and no test manager is
 * installed), isSdkPresent returns false and every request answers "unsupported" cleanly.
 */
public final class AgeSignals {
    private AgeSignals() {}

    interface Reporter {
        void report(byte[] json);
    }

    private static final String MANAGER_FACTORY_CLASS =
            "com.google.android.play.agesignals.AgeSignalsManagerFactory";
    private static final String REQUEST_CLASS =
            "com.google.android.play.agesignals.AgeSignalsRequest";
    private static final String ON_COMPLETE_LISTENER_CLASS =
            "com.google.android.gms.tasks.OnCompleteListener";

    // AgeSignalsVerificationStatus values (com.google.android.play.agesignals.model.AgeSignalsVerificationStatus).
    private static final int STATUS_VERIFIED = 0;
    private static final int STATUS_SUPERVISED = 1;
    private static final int STATUS_SUPERVISED_APPROVAL_PENDING = 2;
    private static final int STATUS_SUPERVISED_APPROVAL_DENIED = 3;
    private static final int STATUS_UNKNOWN = 4;
    private static final int STATUS_DECLARED = 5;

    // AgeRangeSource values (v0.0.4+ com.google.android.play.agesignals.model.AgeRangeSource).
    private static final int SOURCE_UNSPECIFIED = 0;
    private static final int SOURCE_TIER_A = 1;
    private static final int SOURCE_TIER_B = 2;
    private static final int SOURCE_TIER_C = 3;
    private static final int SOURCE_TIER_D = 4;

    // AgeSignalsErrorCode values indicating the API is unavailable on this device.
    private static final int ERROR_API_NOT_AVAILABLE = -1;
    private static final int ERROR_PLAY_STORE_NOT_FOUND = -2;

    /** Optional test manager (such as FakeAgeSignalsManager) injected by tests or debug hosts. */
    private static volatile Object testManager;

    /**
     * Installs an AgeSignalsManager instance (such as Play's FakeAgeSignalsManager) to use in
     * place of AgeSignalsManagerFactory.create(context), or null to restore the default factory.
     */
    public static void setTestManager(Object manager) {
        testManager = manager;
    }

    /** Reports whether the Play Age Signals classes are on the classpath or a test manager is set. */
    static boolean isSdkPresent() {
        if (testManager != null) {
            return true;
        }
        try {
            Class.forName(MANAGER_FACTORY_CLASS);
            return true;
        } catch (Throwable ignored) {
            return false;
        }
    }

    /** Dispatches one EXT_AGE_SIGNALS JSON request from core.RequestAgeRange. */
    static void handle(Context context, byte[] payload, Reporter reporter) {
        long surface = 0;
        long count = 0;
        try {
            JSONObject cmd = new JSONObject(new String(payload, StandardCharsets.UTF_8));
            surface = cmd.optLong("surface");
            count = cmd.optLong("count");
            if (!isSdkPresent()) {
                replyError(reporter, surface, count, "unsupported", "");
                return;
            }
            Object manager = testManager;
            if (manager == null) {
                if (context == null) {
                    replyError(reporter, surface, count, "unsupported", "no Android context");
                    return;
                }
                Context appContext = context.getApplicationContext();
                Context ctx = appContext != null ? appContext : context;
                Class<?> factory = Class.forName(MANAGER_FACTORY_CLASS);
                manager = factory.getMethod("create", Context.class).invoke(null, ctx);
            }
            if (manager == null) {
                replyError(reporter, surface, count, "unsupported", "");
                return;
            }
            Class<?> requestClass = Class.forName(REQUEST_CLASS);
            Object builder = requestClass.getMethod("builder").invoke(null);
            Object request = builder.getClass().getMethod("build").invoke(builder);
            Method check = findCheckMethod(manager.getClass(), requestClass);
            Object task = check.invoke(manager, request);
            final long replySurface = surface;
            final long replyCount = count;
            addCompleteListener(task, completed -> {
                try {
                    if (!isTaskSuccessful(completed)) {
                        replyTaskError(reporter, replySurface, replyCount, completed);
                        return;
                    }
                    Object result = taskResult(completed);
                    replyResult(reporter, replySurface, replyCount, result);
                } catch (Throwable t) {
                    replyError(reporter, replySurface, replyCount, errorCodeFor(t), messageOf(t));
                }
            });
        } catch (Throwable t) {
            replyError(reporter, surface, count, errorCodeFor(t), messageOf(t));
        }
    }

    private static Method findCheckMethod(Class<?> managerClass, Class<?> requestClass) throws NoSuchMethodException {
        try {
            return managerClass.getMethod("checkAgeSignals", requestClass);
        } catch (NoSuchMethodException ignored) {
            for (Method m : managerClass.getMethods()) {
                if ("checkAgeSignals".equals(m.getName()) && m.getParameterCount() == 1) {
                    return m;
                }
            }
            throw new NoSuchMethodException(managerClass.getName() + ".checkAgeSignals");
        }
    }

    private static void replyResult(Reporter reporter, long surface, long count, Object result) throws Exception {
        int lower = 0;
        int upper = 0;
        String declared = "unknown";
        String supervision = "none";
        String installId = "";

        if (result != null) {
            Integer low = invokeInt(result, "ageLower");
            Integer high = invokeInt(result, "ageUpper");
            if (low != null && low > 0) {
                lower = low;
            }
            if (high != null && high > 0) {
                upper = high;
            }
            Object idObj = invokeOptional(result, "installId");
            if (idObj instanceof String) {
                installId = (String) idObj;
            }

            boolean resolvedFromSource = false;
            Integer source = invokeInt(result, "ageRangeSource");
            if (source != null && source != SOURCE_UNSPECIFIED) {
                resolvedFromSource = true;
                switch (source) {
                    case SOURCE_TIER_A:
                        declared = "selfDeclared";
                        break;
                    case SOURCE_TIER_B:
                        declared = "guardianDeclared";
                        supervision = "active";
                        break;
                    case SOURCE_TIER_C:
                    case SOURCE_TIER_D:
                        declared = "verified";
                        break;
                    default:
                        declared = "unknown";
                        break;
                }
                Object changeStatus = invokeOptional(result, "significantChangeStatus");
                String mappedSupervision = mapSignificantChangeStatus(changeStatus);
                if (mappedSupervision != null) {
                    supervision = mappedSupervision;
                }
            }

            if (!resolvedFromSource) {
                Integer status = invokeInt(result, "userStatus");
                if (status != null) {
                    switch (status) {
                        case STATUS_VERIFIED:
                            declared = "verified";
                            supervision = "none";
                            break;
                        case STATUS_SUPERVISED:
                            declared = "guardianDeclared";
                            supervision = "active";
                            break;
                        case STATUS_SUPERVISED_APPROVAL_PENDING:
                            declared = "guardianDeclared";
                            supervision = "approvalPending";
                            break;
                        case STATUS_SUPERVISED_APPROVAL_DENIED:
                            declared = "guardianDeclared";
                            supervision = "approvalDenied";
                            break;
                        case STATUS_DECLARED:
                            declared = "selfDeclared";
                            supervision = "none";
                            break;
                        case STATUS_UNKNOWN:
                        default:
                            declared = "unknown";
                            supervision = "none";
                            break;
                    }
                }
            }
        }

        JSONObject out = new JSONObject();
        out.put("surface", surface);
        out.put("count", count);
        out.put("lower", lower);
        out.put("upper", upper);
        out.put("declared", declared);
        out.put("supervision", supervision);
        if (!installId.isEmpty()) {
            out.put("installId", installId);
        }
        reporter.report(out.toString().getBytes(StandardCharsets.UTF_8));
    }

    private static String mapSignificantChangeStatus(Object status) {
        if (status == null) {
            return null;
        }
        if (status instanceof Number) {
            switch (((Number) status).intValue()) {
                case 1:
                    return "active";
                case 2:
                    return "approvalPending";
                case 3:
                    return "approvalDenied";
                default:
                    return null;
            }
        }
        String name = status.toString();
        if ("APPROVED".equals(name)) {
            return "active";
        }
        if ("PENDING".equals(name)) {
            return "approvalPending";
        }
        if ("DECLINED".equals(name)) {
            return "approvalDenied";
        }
        return null;
    }

    private static Object invokeOptional(Object target, String methodName) {
        try {
            Method m = target.getClass().getMethod(methodName);
            return m.invoke(target);
        } catch (Throwable ignored) {
            return null;
        }
    }

    private static Integer invokeInt(Object target, String methodName) {
        Object v = invokeOptional(target, methodName);
        if (v instanceof Number) {
            return ((Number) v).intValue();
        }
        return null;
    }

    private interface TaskCallback {
        void onComplete(Object task);
    }

    private static void addCompleteListener(Object task, TaskCallback callback) throws Exception {
        Class<?> listenerClass = Class.forName(ON_COMPLETE_LISTENER_CLASS);
        Object listener = Proxy.newProxyInstance(
                listenerClass.getClassLoader(),
                new Class<?>[] {listenerClass},
                (proxy, method, args) -> {
                    switch (method.getName()) {
                        case "hashCode":
                            return System.identityHashCode(proxy);
                        case "equals":
                            return proxy == args[0];
                        case "toString":
                            return "NsgoAgeSignalsListener";
                        case "onComplete":
                            if (args != null && args.length > 0) {
                                callback.onComplete(args[0]);
                            }
                            return null;
                        default:
                            return null;
                    }
                });
        Method addListener = task.getClass().getMethod("addOnCompleteListener", listenerClass);
        addListener.invoke(task, listener);
    }

    private static boolean isTaskSuccessful(Object task) throws Exception {
        Object ok = task.getClass().getMethod("isSuccessful").invoke(task);
        return Boolean.TRUE.equals(ok);
    }

    private static Object taskResult(Object task) throws Exception {
        return task.getClass().getMethod("getResult").invoke(task);
    }

    private static void replyTaskError(Reporter reporter, long surface, long count, Object task) {
        try {
            Object canceled = task.getClass().getMethod("isCanceled").invoke(task);
            if (Boolean.TRUE.equals(canceled)) {
                replyError(reporter, surface, count, "failed", "age signals request was canceled");
                return;
            }
            Throwable ex = (Throwable) task.getClass().getMethod("getException").invoke(task);
            if (ex != null) {
                replyError(reporter, surface, count, errorCodeFor(ex), messageOf(ex));
                return;
            }
        } catch (Throwable t) {
            replyError(reporter, surface, count, errorCodeFor(t), messageOf(t));
            return;
        }
        replyError(reporter, surface, count, "failed", "");
    }

    private static String errorCodeFor(Throwable t) {
        Throwable cur = unwrap(t);
        if (cur instanceof ClassNotFoundException || cur instanceof NoClassDefFoundError) {
            return "unsupported";
        }
        Integer code = readErrorCode(cur);
        if (code != null && (code == ERROR_API_NOT_AVAILABLE || code == ERROR_PLAY_STORE_NOT_FOUND)) {
            return "unsupported";
        }
        return "failed";
    }

    private static Integer readErrorCode(Throwable t) {
        if (t == null) {
            return null;
        }
        try {
            Method m = t.getClass().getMethod("getErrorCode");
            Object v = m.invoke(t);
            if (v instanceof Number) {
                return ((Number) v).intValue();
            }
        } catch (Throwable ignored) {}
        return null;
    }

    private static Throwable unwrap(Throwable t) {
        while (t instanceof InvocationTargetException && t.getCause() != null) {
            t = t.getCause();
        }
        return t;
    }

    private static String messageOf(Throwable t) {
        Throwable cur = unwrap(t);
        if (cur == null) {
            return "";
        }
        String msg = cur.getMessage();
        return msg != null && !msg.isEmpty() ? msg : cur.getClass().getSimpleName();
    }

    private static void replyError(Reporter reporter, long surface, long count, String error, String message) {
        try {
            JSONObject out = new JSONObject();
            out.put("surface", surface);
            out.put("count", count);
            out.put("error", error);
            if (message != null && !message.isEmpty()) {
                out.put("message", message);
            }
            reporter.report(out.toString().getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {}
    }
}
