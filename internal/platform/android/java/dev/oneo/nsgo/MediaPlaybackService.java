package dev.oneo.nsgo;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.pm.ServiceInfo;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.util.Log;

/**
 * Android mediaPlayback foreground service backing NowPlaying, keeping NsgoEngine
 * and audio playback alive while the app is backgrounded or its Activity is destroyed.
 *
 * nsgo.yaml's android.media_playback: true declares MediaPlaybackService with
 * foregroundServiceType="mediaPlayback" alongside FOREGROUND_SERVICE,
 * FOREGROUND_SERVICE_MEDIA_PLAYBACK and POST_NOTIFICATIONS. An app without it
 * still publishes Now Playing, but its audio pauses when its view is hidden.
 */
public final class MediaPlaybackService extends Service {
    private static final String TAG = "nsgo";
    private static final Handler main = new Handler(Looper.getMainLooper());

    // Guarded by MediaPlaybackService.class.
    private static NsgoEngine owner;
    private static Notification currentNotification;
    private static boolean active;
    private static boolean foreground;
    private static MediaPlaybackService service;

    // Main-thread owned.
    private int lastStart;

    /** Reports whether the app's manifest declares MediaPlaybackService. */
    static boolean declared(Context context) {
        try {
            context.getPackageManager().getServiceInfo(new ComponentName(context, MediaPlaybackService.class), 0);
            return true;
        } catch (PackageManager.NameNotFoundException e) {
            return false;
        }
    }

    /** Whether engine publishes Now Playing through the service, playing or paused, so its audio players may play while its view is hidden or kept off screen. */
    static synchronized boolean publishes(NsgoEngine engine) {
        return engine != null && owner == engine;
    }

    /** The service's state for TestAgent, as JSON. */
    static synchronized String probe(NsgoEngine engine) {
        return "{\"publishes\":" + publishes(engine) + ",\"running\":" + (service != null) + ",\"foreground\":" + foreground + "}";
    }

    /** Starts or updates the mediaPlayback foreground service with notification. */
    static boolean startOrUpdate(Context context, NsgoEngine engine, Notification notification) {
        if (!declared(context) || notification == null) return false;
        MediaPlaybackService running = null;
        boolean alreadyForeground = false;
        synchronized (MediaPlaybackService.class) {
            owner = engine;
            currentNotification = notification;
            active = true;
            if (service != null && foreground) {
                running = service;
                alreadyForeground = true;
            }
        }
        if (alreadyForeground) {
            final MediaPlaybackService svc = running;
            main.post(svc::refresh);
            return true;
        }
        try {
            if (context.startForegroundService(new Intent(context, MediaPlaybackService.class)) != null) {
                return true;
            }
        } catch (RuntimeException e) {
            Log.w(TAG, "mediaPlayback foreground service start failed", e);
        }
        NsgoEngine failed = null;
        synchronized (MediaPlaybackService.class) {
            if (owner == engine && !foreground) {
                active = false;
                failed = owner;
            }
        }
        if (failed != null) failed.mediaPlaybackEnded();
        return false;
    }

    /** Demotes the service out of foreground on pause so the notification stays dismissible. */
    static void pause(NsgoEngine engine, Notification notification) {
        MediaPlaybackService svc;
        boolean notifyEnded = false;
        synchronized (MediaPlaybackService.class) {
            if (owner != engine) return;
            currentNotification = notification;
            if (active) {
                active = false;
                notifyEnded = true;
            }
            svc = service;
        }
        if (svc != null) main.post(svc::demote);
        if (notifyEnded && engine != null) engine.mediaPlaybackEnded();
    }

    /** Stops the service and removes its notification when Now Playing is cleared, which ends a paused session's hold on the engine too. */
    static void stop(NsgoEngine engine) {
        MediaPlaybackService svc;
        synchronized (MediaPlaybackService.class) {
            if (owner != engine) return;
            active = false;
            owner = null;
            currentNotification = null;
            svc = service;
        }
        if (svc != null) main.post(svc::idle);
        if (engine != null) engine.mediaPlaybackEnded();
    }

    /** Cleans up when owner's Go process exits or its engine is destroyed. */
    static void ownerEnded(NsgoEngine engine) {
        MediaPlaybackService svc;
        synchronized (MediaPlaybackService.class) {
            if (owner != engine) return;
            active = false;
            owner = null;
            currentNotification = null;
            svc = service;
        }
        if (svc != null) main.post(svc::idle);
    }

    @Override
    public void onCreate() {
        super.onCreate();
        synchronized (MediaPlaybackService.class) {
            service = this;
        }
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        Notification initial;
        synchronized (MediaPlaybackService.class) {
            lastStart = startId;
            initial = currentNotification;
        }
        if (initial == null) {
            initial = fallbackNotification();
        }
        // Always call startForeground once startForegroundService launched us, even if
        // playback paused or cleared in the meantime, to satisfy Android's FGS contract.
        try {
            if (Build.VERSION.SDK_INT >= 29) {
                startForeground(NowPlaying.NOTIFICATION_ID, initial, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK);
            } else {
                startForeground(NowPlaying.NOTIFICATION_ID, initial);
            }
        } catch (RuntimeException e) {
            Log.w(TAG, "mediaPlayback startForeground failed", e);
            NsgoEngine failed = null;
            synchronized (MediaPlaybackService.class) {
                foreground = false;
                if (active) {
                    active = false;
                    failed = owner;
                }
            }
            if (failed != null) failed.mediaPlaybackEnded();
            idle();
            return START_NOT_STICKY;
        }

        boolean shouldIdle = false;
        boolean shouldDemote = false;
        boolean changed = false;
        synchronized (MediaPlaybackService.class) {
            if (active) {
                foreground = true;
                changed = (currentNotification != null && currentNotification != initial);
            } else if (owner != null && currentNotification != null) {
                foreground = false;
                shouldDemote = true;
            } else {
                foreground = false;
                shouldIdle = true;
            }
        }
        if (shouldIdle) {
            idle();
        } else if (shouldDemote) {
            demote();
        } else if (changed) {
            refresh();
        }
        return START_NOT_STICKY;
    }

    @Override
    public void onDestroy() {
        NsgoEngine orphaned = null;
        synchronized (MediaPlaybackService.class) {
            if (service == this) service = null;
            foreground = false;
            if (active) {
                active = false;
                orphaned = owner;
                owner = null;
                currentNotification = null;
            }
        }
        if (orphaned != null) orphaned.mediaPlaybackEnded();
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    private void refresh() {
        Notification notif;
        synchronized (MediaPlaybackService.class) {
            if (!active || !foreground || service != this) return;
            notif = currentNotification;
        }
        if (notif == null) return;
        try {
            NotificationManager manager = getSystemService(NotificationManager.class);
            if (manager != null) manager.notify(NowPlaying.NOTIFICATION_ID, notif);
        } catch (RuntimeException ignored) {
        }
    }

    private void demote() {
        synchronized (MediaPlaybackService.class) {
            if (active || service != this) return;
            foreground = false;
        }
        stopForeground(STOP_FOREGROUND_DETACH);
    }

    private void idle() {
        int start;
        synchronized (MediaPlaybackService.class) {
            if (active || service != this) return;
            foreground = false;
            start = lastStart;
        }
        stopForeground(STOP_FOREGROUND_REMOVE);
        stopSelf(start);
    }

    private Notification fallbackNotification() {
        NotificationManager manager = getSystemService(NotificationManager.class);
        if (manager != null && manager.getNotificationChannel(NowPlaying.CHANNEL_ID) == null) {
            NotificationChannel channel = new NotificationChannel(
                    NowPlaying.CHANNEL_ID, "Now Playing", NotificationManager.IMPORTANCE_LOW);
            channel.setShowBadge(false);
            manager.createNotificationChannel(channel);
        }
        return new Notification.Builder(this, NowPlaying.CHANNEL_ID)
                .setSmallIcon(android.R.drawable.ic_media_play)
                .setContentTitle(getApplicationInfo().loadLabel(getPackageManager()))
                .setOnlyAlertOnce(true)
                .build();
    }
}
