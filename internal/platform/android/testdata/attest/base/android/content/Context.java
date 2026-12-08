package android.content;

import android.content.pm.PackageManager;

public class Context {
    public final PackageManager pm = new PackageManager();

    public Context getApplicationContext() {
        return this;
    }

    public PackageManager getPackageManager() {
        return pm;
    }

    public String getPackageName() {
        return "dev.nsgo.example";
    }
}
