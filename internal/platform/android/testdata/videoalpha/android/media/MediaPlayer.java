package android.media;

import android.content.Context;
import android.content.res.AssetFileDescriptor;
import android.net.Uri;
import android.view.Surface;
import java.io.IOException;
import java.util.Map;

public class MediaPlayer {
    public static final int MEDIA_INFO_BUFFERING_START = 701;
    public static final int MEDIA_INFO_BUFFERING_END = 702;
    public static final int SEEK_CLOSEST = 3;

    public interface OnPreparedListener { void onPrepared(MediaPlayer mp); }
    public interface OnVideoSizeChangedListener { void onVideoSizeChanged(MediaPlayer mp, int w, int h); }
    public interface OnCompletionListener { void onCompletion(MediaPlayer mp); }
    public interface OnSeekCompleteListener { void onSeekComplete(MediaPlayer mp); }
    public interface OnInfoListener { boolean onInfo(MediaPlayer mp, int what, int extra); }
    public interface OnErrorListener { boolean onError(MediaPlayer mp, int what, int extra); }

    public static MediaPlayer lastInstance;
    public static int nextDuration = 120_000;
    public static boolean nextFailSeek;

    private final PlaybackParams params = new PlaybackParams();
    private OnPreparedListener preparedListener;
    public int duration = nextDuration;
    public int currentPosition;
    public boolean playing;
    public boolean failSeek = nextFailSeek;
    public int seekCalls;
    public long lastSeekMs = -1;

    public MediaPlayer() {
        lastInstance = this;
    }

    public void setOnPreparedListener(OnPreparedListener l) { preparedListener = l; }
    public void setOnVideoSizeChangedListener(OnVideoSizeChangedListener l) {}
    public void setOnCompletionListener(OnCompletionListener l) {}
    public void setOnSeekCompleteListener(OnSeekCompleteListener l) {}
    public void setOnInfoListener(OnInfoListener l) {}
    public void setOnErrorListener(OnErrorListener l) {}
    public void setSurface(Surface s) {}
    public void setAudioAttributes(AudioAttributes a) {}
    public void setDataSource(Context ctx, Uri uri) throws IOException {}
    public void setDataSource(Context ctx, Uri uri, Map<String, String> headers) throws IOException {}
    public void setDataSource(AssetFileDescriptor fd) throws IOException {}
    public void setDataSource(String path) throws IOException {}
    public void prepareAsync() {}
    public void triggerPrepared() {
        if (preparedListener != null) preparedListener.onPrepared(this);
    }
    public void start() { playing = true; }
    public void pause() { playing = false; }
    public void release() { playing = false; }
    public void setVolume(float left, float right) {}
    public void seekTo(int msec) {
        seekCalls++;
        if (failSeek) throw new IllegalStateException("simulated seek failure");
        lastSeekMs = msec;
        currentPosition = msec;
    }
    public void seekTo(long msec, int mode) {
        seekCalls++;
        if (failSeek) throw new IllegalStateException("simulated seek failure");
        lastSeekMs = msec;
        currentPosition = (int) msec;
    }
    public boolean isPlaying() { return playing; }
    public int getDuration() { return duration; }
    public int getCurrentPosition() { return currentPosition; }
    public int getVideoWidth() { return 640; }
    public int getVideoHeight() { return 360; }
    public int getAudioSessionId() { return 0; }
    public PlaybackParams getPlaybackParams() { return params; }
    public void setPlaybackParams(PlaybackParams p) {}
}
