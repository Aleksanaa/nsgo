package android.widget;

import android.content.Context;
import android.view.ViewGroup;

public class SearchView extends ViewGroup {
    public interface OnQueryTextListener {
        boolean onQueryTextSubmit(String query);
        boolean onQueryTextChange(String newText);
    }

    private CharSequence queryHint = "";
    private CharSequence query = "";
    private OnQueryTextListener listener;

    public SearchView(Context context) { super(context); }
    public void setQueryHint(CharSequence hint) { this.queryHint = hint; }
    public CharSequence getQueryHint() { return queryHint; }
    public CharSequence getQuery() { return query; }
    public void setOnQueryTextListener(OnQueryTextListener l) { this.listener = l; }
    public void setQuery(CharSequence q, boolean submit) {
        String next = q != null ? q.toString() : "";
        String prev = query != null ? query.toString() : "";
        this.query = next;
        if (!next.equals(prev) && listener != null) {
            listener.onQueryTextChange(next);
        }
        if (submit && listener != null) {
            listener.onQueryTextSubmit(next);
        }
    }
}
