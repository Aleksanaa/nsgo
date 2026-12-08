package dev.oneo.nsgo;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.media.AudioAttributes;
import android.media.AudioDeviceCallback;
import android.media.AudioDeviceInfo;
import android.media.AudioManager;
import android.media.AudioPlaybackConfiguration;
import android.media.MediaExtractor;
import android.media.MediaFormat;
import android.media.SoundPool;
import android.os.Build;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.Looper;
import android.os.SystemClock;
import android.util.SparseArray;

import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.File;
import java.io.IOException;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.function.Consumer;

/** One engine's SoundPool and players. Sound commands use the UI thread and players own a media looper. */
final class Audio {
    // The driver's AudioCommand.
    private static final int LOAD = 0, PLAY = 1, STOP = 2, UNLOAD = 3, OPEN = 4,
            PRELOAD = 5, RESUME = 6, PAUSE = 7, SEEK = 8, SET = 9, CLOSE = 10,
            PLAYBACK_SET = 12, PLAYBACK_STOP = 13, PLAYBACK_PAUSE = 14, PLAYBACK_RESUME = 15,
            SET_MONO = 16;
    // The driver's AudioPhase.
    static final int LOADED = 0, OPENED = 1, PLAYING = 2, PAUSED = 3, PROGRESS = 4,
            BUFFER = 5, ENDED = 6, FAILURE = 7, PLAYBACK_ENDED = 9,
            INTERRUPTED = 10, ROUTE_CHANGED = 11, OTHER_AUDIO = 12;
    // The driver's AudioPauseReason, AudioInterruptionKind and AudioRouteChange.
    static final int PAUSE_APP = 1, PAUSE_SYSTEM = 2;
    static final int INTERRUPTION_BEGAN = 1, INTERRUPTION_ENDED = 2;
    static final int ROUTE_DEVICE_UNAVAILABLE = 1, ROUTE_NEW_DEVICE = 2;
    private static final long NOISY_DEDUP_NANOS = 500_000_000L;
    private static final int MAX_VOICES = 32;
    /** SoundPool truncates decoded 16-bit PCM after 1 MiB. */
    private static final long MAX_SAMPLE_BYTES = 1L << 20;

    private static final class Sound {
        final int owner, id;
        final long limit, maxDuration;
        Future<?> inspecting;
        int sample;
        long duration, bytes;
        boolean loaded;

        Sound(int owner, int id, long limit, long maxDuration) {
            this.owner = owner;
            this.id = id;
            this.limit = limit;
            this.maxDuration = maxDuration;
        }
    }

    private static final class Voice {
        final Sound sound;
        final int stream, playback;
        float volume, left, right;
        /** A looping voice repeats until stopped: it has no remaining time and no completion. */
        final boolean loop;
        boolean paused;
        long changed;
        double remaining;
        float rate;
        Runnable completion;

        Voice(Sound sound, int playback, int stream, float volume, float left, float right, float rate, boolean loop, long now) {
            this.sound = sound;
            this.loop = loop;
            this.playback = playback;
            this.stream = stream;
            this.volume = volume;
            this.left = left;
            this.right = right;
            this.rate = rate;
            this.changed = now;
            this.remaining = sound.duration * 1000.0;
        }

        void advance(long now) {
            if (!loop && !paused) remaining = Math.max(0, remaining - Math.max(0, now - changed) * (double) rate);
            changed = now;
        }
    }

    private final Context context;
    private final Downloads.Writer out;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private final SparseArray<Sound> sounds = new SparseArray<>();
    private final SparseArray<Sound> loading = new SparseArray<>();
    private final ArrayList<Voice> voices = new ArrayList<>();
    private final SparseArray<AudioPlayer> players = new SparseArray<>(); // media looper only
    private SoundPool pool;
    private ExecutorService inspectors;
    private HandlerThread playerThread;
    private Handler media;
    private boolean mono;
    private final AtomicInteger playingPlayers = new AtomicInteger();
    private volatile boolean observing;
    private volatile int observerOwner = 0;
    private BroadcastReceiver noisyReceiver;
    private AudioDeviceCallback deviceCallback;
    private AudioManager.AudioPlaybackCallback playbackCallback;
    private final HashSet<Integer> outputDeviceIds = new HashSet<>();
    private long lastUnavailableNanos;
    private boolean lastOtherAudio;

    Audio(Context context, Downloads.Writer out) {
        this.context = context.getApplicationContext();
        this.out = out;
    }

    static boolean otherAudioPlaying(Context context) {
        AudioManager am = context.getSystemService(AudioManager.class);
        return am != null && am.isMusicActive();
    }

    void observe(int owner) {
        observerOwner = owner;
        if (observing) {
            refreshOtherAudio();
            return;
        }
        observing = true;
        AudioManager am = context.getSystemService(AudioManager.class);
        noisyReceiver = new BroadcastReceiver() {
            @Override
            public void onReceive(Context ignored, Intent intent) {
                if (AudioManager.ACTION_AUDIO_BECOMING_NOISY.equals(intent.getAction())) {
                    long now = SystemClock.elapsedRealtimeNanos();
                    if (now - lastUnavailableNanos > NOISY_DEDUP_NANOS) {
                        lastUnavailableNanos = now;
                        reportExtra(observerOwner, 0, ROUTE_CHANGED, ROUTE_DEVICE_UNAVAILABLE);
                    }
                }
            }
        };
        IntentFilter noisyFilter = new IntentFilter(AudioManager.ACTION_AUDIO_BECOMING_NOISY);
        if (Build.VERSION.SDK_INT >= 33) {
            context.registerReceiver(noisyReceiver, noisyFilter, Context.RECEIVER_NOT_EXPORTED);
        } else {
            context.registerReceiver(noisyReceiver, noisyFilter);
        }
        if (am != null) {
            outputDeviceIds.clear();
            for (AudioDeviceInfo dev : am.getDevices(AudioManager.GET_DEVICES_OUTPUTS)) {
                if (dev.isSink()) outputDeviceIds.add(dev.getId());
            }
            deviceCallback = new AudioDeviceCallback() {
                @Override
                public void onAudioDevicesAdded(AudioDeviceInfo[] added) {
                    boolean addedSink = false;
                    for (AudioDeviceInfo dev : added) {
                        if (dev.isSink() && outputDeviceIds.add(dev.getId())) addedSink = true;
                    }
                    if (addedSink) reportExtra(observerOwner, 0, ROUTE_CHANGED, ROUTE_NEW_DEVICE);
                }

                @Override
                public void onAudioDevicesRemoved(AudioDeviceInfo[] removed) {
                    boolean removedSink = false;
                    for (AudioDeviceInfo dev : removed) {
                        if (dev.isSink() && outputDeviceIds.remove(dev.getId())) removedSink = true;
                    }
                    if (removedSink) {
                        lastUnavailableNanos = SystemClock.elapsedRealtimeNanos();
                        reportExtra(observerOwner, 0, ROUTE_CHANGED, ROUTE_DEVICE_UNAVAILABLE);
                    }
                }
            };
            am.registerAudioDeviceCallback(deviceCallback, ui);
            playbackCallback = new AudioManager.AudioPlaybackCallback() {
                @Override
                public void onPlaybackConfigChanged(List<AudioPlaybackConfiguration> configs) {
                    refreshOtherAudio();
                }
            };
            am.registerAudioPlaybackCallback(playbackCallback, ui);
        }
        lastOtherAudio = otherAudioPlaying(context);
        reportExtra(observerOwner, 0, OTHER_AUDIO, lastOtherAudio ? 1 : 0);
    }

    void refreshOtherAudio() {
        if (!observing) return;
        boolean active = otherAudioPlaying(context);
        if (active && playingPlayers.get() > 0 && !lastOtherAudio) return;
        if (active != lastOtherAudio) {
            lastOtherAudio = active;
            reportExtra(observerOwner, 0, OTHER_AUDIO, active ? 1 : 0);
        }
    }

    void playerPlayingChanged(int delta) {
        int count = playingPlayers.addAndGet(delta);
        if (count == 0 && observing) ui.post(this::refreshOtherAudio);
    }

    void reportInterruption(int owner, int kind, boolean shouldResume) {
        int target = observing ? observerOwner : owner;
        reportExtra(target, 0, INTERRUPTED, kind | (shouldResume ? 0x80 : 0));
    }

    void command(int owner, boolean playbackAllowed, DataInputStream in) throws IOException {
        int id = in.readInt(), command = in.readUnsignedByte();
        int playback = in.readInt();
        switch (command) {
            case LOAD: {
                String source = source(in);
                Sound sound = new Sound(owner, id, in.readLong(), in.readLong());
                sounds.put(id, sound);
                if (source != null) load(sound, source);
                break;
            }
            case PLAY: {
                float volume = in.readFloat(), left = in.readFloat(), right = in.readFloat(), rate = in.readFloat();
                boolean loop = in.readBoolean();
                play(sounds.get(id), playback, volume, left, right, rate, loop);
                break;
            }
            case PLAYBACK_SET:
                setPlayback(id, playback, in.readFloat(), in.readFloat(), in.readFloat(), in.readFloat());
                break;
            case PLAYBACK_STOP:
                stopPlayback(id, playback);
                break;
            case PLAYBACK_PAUSE:
                pausePlayback(id, playback);
                break;
            case PLAYBACK_RESUME:
                resumePlayback(id, playback);
                break;
            case SET_MONO:
                setMono(in.readBoolean());
                break;
            case STOP:
                stop(sounds.get(id));
                break;
            case UNLOAD:
                unload(id);
                break;
            case OPEN: {
                String source = source(in);
                float volume = in.readFloat(), rate = in.readFloat();
                boolean loop = in.readBoolean();
                int session = in.readUnsignedByte();
                long interval = in.readLong(), position = in.readLong(), loopStart = in.readLong();
                if (media == null) {
                    playerThread = new HandlerThread("nsgo-audio-player");
                    playerThread.start();
                    media = new Handler(playerThread.getLooper());
                }
                Handler handler = media;
                handler.post(() -> players.put(id, new AudioPlayer(this, context, handler, owner, id,
                        source, volume, rate, loop, loopStart, session, interval, position)));
                break;
            }
            case PRELOAD:
                player(id, AudioPlayer::preload);
                break;
            case RESUME:
                player(id, p -> p.play(playbackAllowed));
                break;
            case PAUSE:
                player(id, p -> p.pause(PAUSE_APP));
                break;
            case SEEK: {
                long position = in.readLong();
                player(id, p -> p.seek(position));
                break;
            }
            case SET: {
                float volume = in.readFloat(), rate = in.readFloat();
                boolean loop = in.readBoolean();
                player(id, p -> p.set(volume, rate, loop));
                break;
            }
            case CLOSE:
                player(id, p -> { players.remove(id); p.close(); });
                break;
            default:
                throw new IOException("unknown audio command " + command);
        }
    }

    private static String source(DataInputStream in) throws IOException {
        return in.readBoolean() ? null : Protocol.readString(in);
    }

    private void player(int id, Consumer<AudioPlayer> command) {
        if (media != null) media.post(() -> {
            AudioPlayer p = players.get(id);
            if (p != null) command.accept(p);
        });
    }

    void file(int owner, int id, String path, String code, String message) {
        Sound sound = sounds.get(id);
        if (sound != null) {
            if (sound.owner != owner) return;
            if (code.isEmpty()) load(sound, path);
            else soundFailed(sound, code, message);
            return;
        }
        player(id, p -> {
            if (p.owner == owner) p.file(path, code, message);
        });
    }

    private void load(Sound sound, String source) {
        if (inspectors == null) inspectors = Executors.newFixedThreadPool(2, work ->
                new Thread(work, "nsgo-sound-load"));
        sound.inspecting = inspectors.submit(() -> inspect(sound, source));
    }

    private void inspect(Sound sound, String source) {
        File file;
        try {
            file = AudioSource.soundFile(context, source, sound.limit);
        } catch (AudioSource.Limit e) {
            reportSoundFailure(sound, "quota-exceeded", e.getMessage());
            return;
        } catch (IOException | RuntimeException e) {
            reportSoundFailure(sound, AudioSource.remote(source) ? "network" : "not-supported", e.toString());
            return;
        }
        MediaExtractor extractor = new MediaExtractor();
        boolean handedOff = false;
        try {
            extractor.setDataSource(file.getPath());
            for (int i = 0; i < extractor.getTrackCount(); i++) {
                MediaFormat format = extractor.getTrackFormat(i);
                String mime = format.getString(MediaFormat.KEY_MIME);
                if (mime == null || !mime.startsWith("audio/")) continue;
                if (!format.containsKey(MediaFormat.KEY_DURATION) || !format.containsKey(MediaFormat.KEY_SAMPLE_RATE)
                        || !format.containsKey(MediaFormat.KEY_CHANNEL_COUNT)) break;
                long duration = format.getLong(MediaFormat.KEY_DURATION);
                int rate = format.getInteger(MediaFormat.KEY_SAMPLE_RATE);
                int channels = format.getInteger(MediaFormat.KEY_CHANNEL_COUNT);
                if (duration < 0 || rate <= 0 || channels <= 0) break;
                if (duration > sound.maxDuration) {
                    reportSoundFailure(sound, "quota-exceeded", "the sound is longer than its limit of " + sound.maxDuration / 1000 + " ms");
                    return;
                }
                double bytes = Math.ceil(duration * (double) rate / 1000000) * channels * 2;
                if (bytes > MAX_SAMPLE_BYTES) {
                    reportSoundFailure(sound, "quota-exceeded", "decoded audio exceeds Android's 1 MiB SoundPool limit");
                    return;
                }
                handedOff = ui.post(() -> loadSample(sound, file, duration, (long) bytes));
                return;
            }
            reportSoundFailure(sound, "decode", "the source has no audio track with a duration");
        } catch (IOException | RuntimeException e) {
            reportSoundFailure(sound, "decode", e.toString());
        } finally {
            extractor.release();
            if (!handedOff) file.delete();
        }
    }

    private void loadSample(Sound sound, File file, long duration, long bytes) {
        try {
            if (sounds.get(sound.id) != sound) return;
            sound.inspecting = null;
            if (pool == null) {
                AudioAttributes attrs = new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_GAME)
                        .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION).build();
                pool = new SoundPool.Builder().setMaxStreams(MAX_VOICES).setAudioAttributes(attrs).build();
                pool.setOnLoadCompleteListener((current, sample, status) -> {
                    Sound ready = loading.get(sample);
                    loading.remove(sample);
                    if (current != pool || ready == null) return;
                    if (status != 0) {
                        soundFailed(ready, "decode", "SoundPool load failed (" + status + ")");
                        return;
                    }
                    ready.loaded = true;
                    report(ready.owner, ready.id, LOADED, ready.duration, 0, ready.bytes, 0, 0, false, "", "", 0);
                });
            }
            sound.sample = pool.load(file.getPath(), 1);
            if (sound.sample == 0) {
                soundFailed(sound, "decode", "SoundPool could not load the source");
                return;
            }
            sound.duration = duration;
            sound.bytes = bytes;
            loading.put(sound.sample, sound);
        } catch (RuntimeException e) {
            soundFailed(sound, "failed", e.toString());
        } finally {
            file.delete();
        }
    }

    private void reportSoundFailure(Sound sound, String code, String message) {
        ui.post(() -> soundFailed(sound, code, message));
    }

    private void soundFailed(Sound sound, String code, String message) {
        if (sounds.get(sound.id) != sound) return;
        unload(sound.id);
        failure(sound.owner, sound.id, code, message);
    }

    private void play(Sound sound, int playback, float volume, float left, float right, float rate, boolean loop) {
        if (sound == null || !sound.loaded) return;
        long now = SystemClock.elapsedRealtimeNanos();
        for (int i = voices.size() - 1; i >= 0; i--) {
            Voice voice = voices.get(i);
            voice.advance(now);
            if (!voice.paused && voice.remaining == 0) finishVoice(voice, false);
        }
        if (voices.size() == MAX_VOICES) {
            Voice victim = voices.get(0);
            for (Voice v : voices) {
                if (!v.paused) {
                    victim = v;
                    break;
                }
            }
            finishVoice(victim, true);
        }
        // SoundPool's loop of -1 repeats the sample until the stream stops.
        float lv = mono ? volume : volume * left;
        float rv = mono ? volume : volume * right;
        int stream = pool.play(sound.sample, lv, rv, 1, loop ? -1 : 0, rate);
        if (stream != 0) {
            Voice voice = new Voice(sound, playback, stream, volume, left, right, rate, loop, now);
            voice.completion = () -> finishVoice(voice, false);
            voices.add(voice);
            scheduleVoice(voice);
        } else if (playback != 0) {
            report(sound.owner, sound.id, PLAYBACK_ENDED, 0, 0, 0, 0, 0, false, "", "", playback);
        }
    }

    // SoundPool has no stream completion callback. Schedule one from the
    // decoded duration, adjusting the remaining source time after rate changes.
    private void scheduleVoice(Voice voice) {
        ui.removeCallbacks(voice.completion);
        if (voice.loop || voice.paused) return;
        long delay = (long) Math.ceil(voice.remaining / voice.rate / 1000000);
        ui.postDelayed(voice.completion, delay);
    }

    private void finishVoice(Voice voice, boolean stop) {
        if (!voices.remove(voice)) return;
        ui.removeCallbacks(voice.completion);
        if (stop) pool.stop(voice.stream);
        if (voice.playback != 0) {
            report(voice.sound.owner, voice.sound.id, PLAYBACK_ENDED,
                    voice.sound.duration, 0, 0, 0, 0, false, "", "", voice.playback);
        }
    }

    private void setPlayback(int id, int playback, float volume, float left, float right, float rate) {
        for (Voice voice : voices) if (voice.sound.id == id && voice.playback == playback) {
            voice.advance(SystemClock.elapsedRealtimeNanos());
            if (!voice.loop && !voice.paused && voice.remaining == 0) {
                finishVoice(voice, false);
                return;
            }
            voice.volume = volume;
            voice.left = left;
            voice.right = right;
            pool.setVolume(voice.stream, mono ? volume : volume * left, mono ? volume : volume * right);
            pool.setRate(voice.stream, rate);
            voice.rate = rate;
            scheduleVoice(voice);
            return;
        }
    }

    private void pausePlayback(int id, int playback) {
        for (Voice voice : voices) if (voice.sound.id == id && voice.playback == playback) {
            if (voice.paused) return;
            voice.advance(SystemClock.elapsedRealtimeNanos());
            if (!voice.loop && voice.remaining == 0) {
                finishVoice(voice, false);
                return;
            }
            voice.paused = true;
            ui.removeCallbacks(voice.completion);
            pool.pause(voice.stream);
            return;
        }
    }

    private void resumePlayback(int id, int playback) {
        for (Voice voice : voices) if (voice.sound.id == id && voice.playback == playback) {
            if (!voice.paused) return;
            voice.paused = false;
            voice.changed = SystemClock.elapsedRealtimeNanos();
            pool.resume(voice.stream);
            scheduleVoice(voice);
            return;
        }
    }

    private void setMono(boolean on) {
        if (mono == on) return;
        mono = on;
        if (pool == null) return;
        for (Voice voice : voices) {
            pool.setVolume(voice.stream, mono ? voice.volume : voice.volume * voice.left,
                    mono ? voice.volume : voice.volume * voice.right);
        }
    }

    private void stopPlayback(int id, int playback) {
        for (Voice voice : voices) if (voice.sound.id == id && voice.playback == playback) {
            finishVoice(voice, true);
            return;
        }
    }

    private void stop(Sound sound) {
        if (sound == null) return;
        for (int i = voices.size() - 1; i >= 0; i--) {
            Voice voice = voices.get(i);
            if (voice.sound != sound) continue;
            finishVoice(voice, true);
        }
    }

    private void unload(int id) {
        Sound sound = sounds.get(id);
        if (sound == null) return;
        sounds.remove(id);
        if (sound.inspecting != null) sound.inspecting.cancel(true);
        stop(sound);
        if (sound.sample != 0) {
            loading.remove(sound.sample);
            pool.unload(sound.sample);
        }
    }

    void pauseSurface(int owner) {
        eachPlayer(owner, p -> p.pause(PAUSE_SYSTEM));
    }

    private void eachPlayer(int owner, Consumer<AudioPlayer> action) {
        if (media != null) media.post(() -> {
            for (int i = players.size() - 1; i >= 0; i--) {
                AudioPlayer p = players.valueAt(i);
                if (p.owner == owner) action.accept(p);
            }
        });
    }

    void closeSurface(int owner) {
        for (int i = sounds.size() - 1; i >= 0; i--) {
            Sound sound = sounds.valueAt(i);
            if (sound.owner == owner) unload(sound.id);
        }
        eachPlayer(owner, p -> { players.remove(p.id); p.close(); });
    }

    void close() {
        if (observing) {
            observing = false;
            if (noisyReceiver != null) {
                try { context.unregisterReceiver(noisyReceiver); } catch (IllegalArgumentException ignored) {}
                noisyReceiver = null;
            }
            AudioManager am = context.getSystemService(AudioManager.class);
            if (am != null) {
                if (deviceCallback != null) am.unregisterAudioDeviceCallback(deviceCallback);
                if (playbackCallback != null) am.unregisterAudioPlaybackCallback(playbackCallback);
            }
            deviceCallback = null;
            playbackCallback = null;
        }
        for (int i = sounds.size() - 1; i >= 0; i--) unload(sounds.keyAt(i));
        if (pool != null) { pool.release(); pool = null; }
        if (inspectors != null) inspectors.shutdownNow();
        if (media != null) {
            media.post(() -> {
                for (int i = 0; i < players.size(); i++) players.valueAt(i).close();
                players.clear();
            });
            playerThread.quitSafely();
            media = null;
        }
    }

    void failure(int owner, int id, String code, String message) {
        report(owner, id, FAILURE, 0, 0, 0, 0, 0, false, code, message, 0);
    }

    void report(int owner, int id, int phase, long duration, long position, long bytes,
            int seeks, int laps, boolean buffering, String code, String message) {
        report(owner, id, phase, duration, position, bytes, seeks, laps, buffering, code, message, 0, 0);
    }

    void report(int owner, int id, int phase, long duration, long position, long bytes,
            int seeks, int laps, boolean buffering, String code, String message, int playback) {
        report(owner, id, phase, duration, position, bytes, seeks, laps, buffering, code, message, playback, 0);
    }

    void reportExtra(int owner, int id, int phase, int extra) {
        report(owner, id, phase, 0, 0, 0, 0, 0, false, "", "", 0, extra);
    }

    void report(int owner, int id, int phase, long duration, long position, long bytes,
            int seeks, int laps, boolean buffering, String code, String message, int playback, int extra) {
        ByteArrayOutputStream data = new ByteArrayOutputStream(64);
        DataOutputStream d = new DataOutputStream(data);
        try {
            d.writeInt(owner);
            d.writeInt(id);
            d.writeInt(playback);
            d.writeByte(phase);
            d.writeLong(duration);
            d.writeLong(position);
            d.writeLong(bytes);
            d.writeInt(seeks);
            d.writeInt(laps);
            d.writeBoolean(buffering);
            Protocol.writeString(d, code);
            Protocol.writeString(d, message);
            if (extra != 0 || phase == OTHER_AUDIO) d.writeByte(extra);
        } catch (IOException impossible) {
            throw new AssertionError(impossible);
        }
        out.write(Protocol.AUDIO_REPORT, data.toByteArray());
    }
}
