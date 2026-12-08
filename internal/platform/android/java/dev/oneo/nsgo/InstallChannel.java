package dev.oneo.nsgo;

import android.content.Context;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.os.Bundle;

import java.io.File;

/**
 * Reads the APK's distribution channel for mobile.InstallChannel: first from
 * NSGo's APK Signature Scheme v2 Signing Block entry, falling back to the
 * application manifest's dev.oneo.nsgo.install_channel meta-data.
 */
final class InstallChannel {
    static final String META_DATA_KEY = "dev.oneo.nsgo.install_channel";

    private InstallChannel() {}

    static String read(Context context) {
        if (context == null) return null;
        try {
            ApplicationInfo info = context.getApplicationInfo();
            if (info != null && info.sourceDir != null && !info.sourceDir.isEmpty()) {
                String channel = ApkChannelBlock.read(new File(info.sourceDir));
                if (channel != null && !channel.isEmpty()) return channel;
            }
        } catch (Exception ignored) {
        }
        try {
            ApplicationInfo info = context.getPackageManager().getApplicationInfo(
                    context.getPackageName(), PackageManager.GET_META_DATA);
            Bundle meta = info == null ? null : info.metaData;
            if (meta != null) {
                String channel = meta.getString(META_DATA_KEY);
                if (channel != null) {
                    channel = channel.trim();
                    if (!channel.isEmpty()) return channel;
                }
            }
        } catch (Exception ignored) {
        }
        return null;
    }
}
