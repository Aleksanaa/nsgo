package android.view;

import java.util.LinkedHashMap;
import java.util.Map;

public class Menu {
    public static final int NONE = 0;

    private final Map<Integer, MenuItem> items = new LinkedHashMap<>();

    public MenuItem add(int groupId, int itemId, int order, CharSequence title) {
        MenuItem item = new MenuItem(itemId, title);
        items.put(itemId, item);
        return item;
    }

    public MenuItem findItem(int id) { return items.get(id); }
    public void removeItem(int id) { items.remove(id); }
}
