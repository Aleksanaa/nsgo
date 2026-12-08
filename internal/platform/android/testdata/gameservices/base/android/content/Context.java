package android.content;

import android.content.pm.PackageManager;

public class Context {
    public String packageName = "dev.oneo.nsgo.test";
    public PackageManager packageManager = new PackageManager();

    public Context getApplicationContext() {
        return this;
    }

    public String getPackageName() {
        return packageName;
    }

    public PackageManager getPackageManager() {
        return packageManager;
    }
}
