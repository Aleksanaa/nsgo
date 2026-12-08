package android.content.pm;

public class PackageManager {
    public static final int GET_META_DATA = 0x00000080;

    public ApplicationInfo appInfo = new ApplicationInfo();

    public ApplicationInfo getApplicationInfo(String packageName, int flags) {
        return appInfo;
    }
}
