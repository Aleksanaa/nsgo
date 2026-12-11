package dev.oneo.nsgo;

import android.content.Context;
import android.view.MotionEvent;
import android.view.View;
import android.widget.FrameLayout;
import java.util.ArrayList;
import java.util.List;

/**
 * Checks Android list fling pacing, variable-height scrollBy carry during an
 * active glide, mid-fling braking and immediate direction reversal, and
 * HandleView invalidation coalescing on unchanged layout passes.
 */
public final class FlingPacingCheck {
    public static void main(String[] args) {
        testFlingCarryAndReversal();
        testHandleInvalidationCoalescing();
    }

    private static void testFlingCarryAndReversal() {
        Context ctx = new Context();
        FrameLayout frame = new FrameLayout(ctx);
        frame.setSize(400, 800);
        View content = new View(ctx);
        content.setSize(400, 20000);

        List<Integer> events = new ArrayList<>();
        Scrolling.Host host = new Scrolling.Host() {
            @Override public void scrollEvent(int kind, float x, float y, float zoom) { events.add(kind); }
            @Override public void scrolled(float x, float y, float zoom) {}
            @Override public boolean dismissKeyboard() { return false; }
            @Override public boolean onInput(float rawX, float rawY) { return false; }
            @Override public boolean handlesTap(float rawX, float rawY) { return false; }
        };

        Scrolling.VScroll scroll = new Scrolling.VScroll(ctx, host, 2f, content, frame);
        scroll.setSize(400, 800);
        scroll.addView(content);
        frame.addView(scroll);
        scroll.configure(new Scrolling.Config());

        // Start a fast downward fling (velocityY = +3600 px/s -> +60 px/step in stub OverScroller).
        scroll.fling(3600);
        check(scroll.d.moving(), "fling must mark driver moving");
        check(events.contains(Protocol.EVENT_MOMENTUM_START), "fling must emit EVENT_MOMENTUM_START");

        // Advance 3 animation frames.
        for (int i = 0; i < 3; i++) {
            check(scroll.stepAnimation(), "expected pending animation frame " + i);
        }
        int posBeforeCarry = scroll.getScrollY();
        check(posBeforeCarry > 0, "downward fling must advance scrollY, got " + posBeforeCarry);

        // Simulate recycled variable-height row above viewport growing by +25 pt (+50 px at 2x).
        scroll.scrollByPoints(0, 25f);
        int posAfterCarry = scroll.getScrollY();
        check(posAfterCarry == posBeforeCarry + 50,
                "scrollByPoints during active fling must shift scrollY by +50 px: before=" + posBeforeCarry + " after=" + posAfterCarry);

        // Next animation frame must preserve the +50 px carry instead of jumping back.
        check(scroll.stepAnimation(), "expected animation frame after scrollByPoints");
        int posNextFrame = scroll.getScrollY();
        check(posNextFrame > posAfterCarry,
                "post-carry fling frame must continue forward from shifted position: afterCarry=" + posAfterCarry + " next=" + posNextFrame);

        // Brake active fling with ACTION_DOWN and immediately fling in reverse (upward).
        events.clear();
        MotionEvent down = new MotionEvent(MotionEvent.ACTION_DOWN, 200f, 300f, 100L);
        scroll.dispatchTouchEvent(down);
        check(!scroll.d.moving(), "ACTION_DOWN must stop active fling immediately");
        check(!scroll.hasPendingAnimation(), "cancelled fling must remove its pending animation callback");
        check(events.contains(Protocol.EVENT_MOMENTUM_END), "braking touch must emit EVENT_MOMENTUM_END");

        events.clear();
        int reversalStart = scroll.getScrollY();
        scroll.fling(-3600);
        check(scroll.d.moving(), "reverse fling must mark driver moving");
        check(events.contains(Protocol.EVENT_MOMENTUM_START), "reverse fling must emit EVENT_MOMENTUM_START");

        int prev = reversalStart;
        int steps = 0;
        while (scroll.stepAnimation()) {
            int cur = scroll.getScrollY();
            check(cur <= prev, "reverse fling must move monotonically upward: prev=" + prev + " cur=" + cur);
            prev = cur;
            steps++;
            if (steps > 30) throw new AssertionError("reverse fling did not terminate");
        }
        check(prev < reversalStart, "reverse fling must decrease scrollY: start=" + reversalStart + " end=" + prev);
        check(events.contains(Protocol.EVENT_MOMENTUM_END), "completed reverse fling must emit EVENT_MOMENTUM_END");
        check(events.contains(Protocol.EVENT_SCROLL_END), "completed reverse fling must emit EVENT_SCROLL_END");
    }

    private static void testHandleInvalidationCoalescing() {
        Context ctx = new Context();
        FrameLayout frame = new FrameLayout(ctx);
        frame.setSize(400, 800);
        View content = new View(ctx);
        content.setSize(400, 4000);

        Scrolling.Host host = new Scrolling.Host() {
            @Override public void scrollEvent(int kind, float x, float y, float zoom) {}
            @Override public void scrolled(float x, float y, float zoom) {}
            @Override public boolean dismissKeyboard() { return false; }
            @Override public boolean onInput(float rawX, float rawY) { return false; }
            @Override public boolean handlesTap(float rawX, float rawY) { return false; }
        };

        Scrolling.VScroll scroll = new Scrolling.VScroll(ctx, host, 2f, content, frame);
        scroll.setSize(400, 800);
        scroll.addView(content);
        frame.addView(scroll);
        scroll.configure(new Scrolling.Config());

        Scrolling.HandleView handle = null;
        for (int i = 0; i < frame.getChildCount(); i++) {
            if (frame.getChildAt(i) instanceof Scrolling.HandleView) {
                handle = (Scrolling.HandleView) frame.getChildAt(i);
                break;
            }
        }
        check(handle != null, "expected HandleView overlay to be attached");

        handle.resetInvalidateCount();
        // Repeated layout callbacks with unchanged pos/range/viewport must not re-invalidate the handle.
        scroll.fireLayoutChange();
        content.fireLayoutChange();
        scroll.d.updateHandle();
        check(handle.getInvalidateCount() == 0,
                "unchanged layout passes must not invalidate HandleView, got " + handle.getInvalidateCount());

        // Scrolling must invalidate the handle once.
        scroll.scrollTo(0, 120);
        check(handle.getInvalidateCount() == 1,
                "scroll move must invalidate HandleView once, got " + handle.getInvalidateCount());

        // Growing content range (variable-height row expansion) must invalidate the handle once.
        handle.resetInvalidateCount();
        content.setSize(400, 4200);
        content.fireLayoutChange();
        check(handle.getInvalidateCount() == 1,
                "range change must invalidate HandleView once, got " + handle.getInvalidateCount());
    }

    private static void check(boolean cond, String msg) {
        if (!cond) throw new AssertionError(msg);
    }
}
