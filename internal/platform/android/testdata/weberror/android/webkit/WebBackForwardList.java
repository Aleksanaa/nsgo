package android.webkit;

public class WebBackForwardList {
    private final int size;

    public WebBackForwardList(int size) {
        this.size = size;
    }

    public int getSize() {
        return size;
    }
}
