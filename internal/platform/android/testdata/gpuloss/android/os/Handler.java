package android.os;

import java.util.ArrayDeque;
import java.util.Deque;

public class Handler {
    private static final Deque<Runnable> queue = new ArrayDeque<>();

    public Handler(Looper looper) {}

    public boolean post(Runnable r) {
        queue.addLast(r);
        return true;
    }

    public static void drain() {
        while (!queue.isEmpty()) {
            Runnable r = queue.removeFirst();
            r.run();
        }
    }
}
