package android.view;

import android.graphics.drawable.Drawable;

public class MenuItem {
    public static final int SHOW_AS_ACTION_ALWAYS = 2;
    public static final int SHOW_AS_ACTION_COLLAPSE_ACTION_VIEW = 8;

    public interface OnActionExpandListener {
        boolean onMenuItemActionExpand(MenuItem item);
        boolean onMenuItemActionCollapse(MenuItem item);
    }

    private final int id;
    private CharSequence title;
    private Drawable icon;
    private View actionView;
    private int showAsAction;
    private boolean expanded;
    private OnActionExpandListener expandListener;

    public MenuItem(int id, CharSequence title) {
        this.id = id;
        this.title = title;
    }

    public int getItemId() { return id; }
    public CharSequence getTitle() { return title; }
    public MenuItem setIcon(Drawable icon) { this.icon = icon; return this; }
    public MenuItem setActionView(View view) { this.actionView = view; return this; }
    public View getActionView() { return actionView; }
    public void setShowAsAction(int flags) { this.showAsAction = flags; }
    public int getShowAsAction() { return showAsAction; }
    public MenuItem setOnActionExpandListener(OnActionExpandListener listener) {
        this.expandListener = listener;
        return this;
    }
    public boolean isActionViewExpanded() { return expanded; }
    public boolean expandActionView() {
        if (expanded) return true;
        if (expandListener != null && !expandListener.onMenuItemActionExpand(this)) return false;
        expanded = true;
        return true;
    }
    public boolean collapseActionView() {
        if (!expanded) return true;
        if (expandListener != null && !expandListener.onMenuItemActionCollapse(this)) return false;
        expanded = false;
        return true;
    }
}
