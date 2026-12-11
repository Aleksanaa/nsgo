package org.json;

import java.util.ArrayList;
import java.util.List;

public class JSONArray {
    private final List<Object> items = new ArrayList<>();

    public JSONArray() {}

    public JSONArray put(Object value) {
        items.add(value == null ? JSONObject.NULL : value);
        return this;
    }

    public int length() {
        return items.size();
    }

    public String optString(int index, String fallback) {
        if (index < 0 || index >= items.size()) return fallback;
        Object v = items.get(index);
        if (v == null || v == JSONObject.NULL) return fallback;
        return v.toString();
    }

    @Override
    public String toString() {
        StringBuilder sb = new StringBuilder("[");
        for (int i = 0; i < items.size(); i++) {
            if (i > 0) sb.append(',');
            JSONObject.appendValue(sb, items.get(i));
        }
        return sb.append(']').toString();
    }
}
