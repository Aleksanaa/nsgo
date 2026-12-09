### Breaking

- Standalone Android builds (`nsgo build -target android_arm64`) no longer bundle Google Play Review, Play In-App Updates, or `play-services-*` bytecode in `classes.dex`, as the Android SDK License prohibits redistributing them (#3111, #3634). Apps that need Google Play Review or Play In-App Updates on Android should build with `nsgo build -embed` and add `com.google.android.play:review` / `com.google.android.play:app-update` in their host Gradle build (with the keep rules in `internal/platform/android/runtime/play-review.pro`).
