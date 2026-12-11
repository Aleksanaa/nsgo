package dev.oneo.nsgo;

import android.content.Context;
import android.view.MenuItem;
import android.view.View;
import android.widget.LinearLayout;
import android.widget.SearchView;
import android.widget.Toolbar;
import java.io.DataInputStream;

public final class HeaderSearchCheck {
    public static void main(String[] args) throws Exception {
        Context ctx = new Context();
        Header header = new Header(ctx, 2.0f, () -> {}, new Header.SearchListener() {
            @Override public void onChange(String text) { System.out.println("change:" + text); }
            @Override public void onSubmit(String text) { System.out.println("submit:" + text); }
            @Override public void onCancel() {}
            @Override public void onScopeChange(int index) { System.out.println("scope:" + index); }
        });
        DataInputStream in = new DataInputStream(System.in);
        header.configure(in, id -> null);

        Toolbar toolbar = (Toolbar) header.view.getChildAt(0);
        MenuItem item = toolbar.getMenu().findItem(0x4e534701);
        if (item == null || !(item.getActionView() instanceof SearchView)) {
            throw new AssertionError("missing SearchView menu item");
        }
        SearchView sv = (SearchView) item.getActionView();
        System.out.println("hint=" + sv.getQueryHint() + " tag=" + sv.getTag());

        item.expandActionView();
        sv.setQuery("apple", true);

        LinearLayout scopeBar = (LinearLayout) header.view.getChildAt(2);
        if (scopeBar.getVisibility() != View.VISIBLE || scopeBar.getChildCount() != 2) {
            throw new AssertionError("expected visible scope bar with 2 chips");
        }
        scopeBar.getChildAt(1).performClick();

        item.collapseActionView();
        System.out.println("cancel:query=" + sv.getQuery());
    }
}
