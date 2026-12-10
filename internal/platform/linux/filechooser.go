//go:build linux && !android

package linux

import (
	"os"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
)

// GTK's own file chooser aborts without this schema.
const gtkFileChooserSchema = "org.gtk.gtk4.Settings.FileChooser"

// The oldest FileChooser portal GtkFileDialog uses.
const fileChooserPortalVersion = 3

const fileChooserRefusal = "no file chooser portal and no GSettings schemas installed"

var (
	portalVariantGetUint32 func(v uintptr) uint32
	bindPortalProbe        = sync.OnceFunc(func() {
		bindInputSources()
		purego.RegisterLibFunc(&portalVariantGetUint32, glibLib, "g_variant_get_uint32")
	})
)

// withFileChooser calls refuse instead of show when GTK would draw its
// own chooser without its schema.
func (w *window) withFileChooser(refuse func(why string), show func()) {
	if hasGSettingsSchema(gtkFileChooserSchema) {
		show()
		return
	}
	go func() {
		portal := fileChooserUsesPortal()
		w.post(func() {
			if w.closing {
				return
			}
			if portal {
				show()
			} else {
				refuse(fileChooserRefusal)
			}
		})
	}()
}

// fileChooserUsesPortal blocks on D-Bus; call it off the GTK thread.
var fileChooserUsesPortal = sync.OnceValue(func() bool {
	_, err := os.Stat("/.flatpak-info")
	return gtkUsesPortal(os.Getenv("GDK_DEBUG"), err == nil, portalActivatable, func() uint32 {
		return portalVersion("org.freedesktop.portal.FileChooser")
	}, fileChooserPortalVersion)
})

// gtkUsesPortal is gdk_display_should_use_portal from GTK 4.24.
func gtkUsesPortal(gdkDebug string, sandboxed bool, activatable func() bool, version func() uint32, minVersion uint32) bool {
	switch {
	case gdkDebugFlag(gdkDebug, "no-portals"):
		return false
	case gdkDebugFlag(gdkDebug, "portals"), sandboxed:
		return true
	case !activatable():
		return false
	}
	return version() >= max(minVersion, 1)
}

// gdkDebugFlag parses GDK_DEBUG like GTK: "all" inverts listed flags.
func gdkDebugFlag(value, flag string) bool {
	all, listed := false, false
	for _, f := range strings.FieldsFunc(value, func(ch rune) bool { return strings.ContainsRune(":;, \t", ch) }) {
		switch {
		case strings.EqualFold(f, "all"):
			all = true
		case strings.EqualFold(f, flag):
			listed = true
		}
	}
	return all != listed
}

func portalActivatable() bool {
	bindPortalProbe()
	bus := sessionBus()
	if bus == 0 {
		return false
	}
	var err uintptr
	reply := gDBusConnectionCallSync(bus, cstr("org.freedesktop.DBus"), cstr("/org/freedesktop/DBus"),
		cstr("org.freedesktop.DBus"), cstr("ListActivatableNames"), 0, 0, 0, -1, 0, &err)
	if reply == 0 {
		if err != 0 {
			gErrorFree(err)
		}
		return false
	}
	defer gVariantUnref(reply)
	names := gVariantGetChildValue(reply, 0)
	defer gVariantUnref(names)
	for i := range gVariantNChildren(names) {
		name := gVariantGetChildValue(names, i)
		found := goString(gVariantGetString(name, 0)) == globalShortcutName
		gVariantUnref(name)
		if found {
			return true
		}
	}
	return false
}

// portalVersion is 0 when the portal reports none.
func portalVersion(iface string) uint32 {
	bindPortalProbe()
	bus := sessionBus()
	if bus == 0 {
		return 0
	}
	args := [2]uintptr{gVariantNewString(cstr(iface)), gVariantNewString(cstr("version"))}
	var err uintptr
	reply := gDBusConnectionCallSync(bus, cstr(globalShortcutName), cstr(globalShortcutPath),
		cstr(dbusPropertiesIface), cstr("Get"), gVariantNewTuple(&args[0], 2), 0, 0, -1, 0, &err)
	if reply == 0 {
		if err != 0 {
			gErrorFree(err)
		}
		return 0
	}
	defer gVariantUnref(reply)
	boxed := gVariantGetChildValue(reply, 0)
	defer gVariantUnref(boxed)
	v := gVariantGetVariant(boxed)
	defer gVariantUnref(v)
	if goString(gVariantGetTypeString(v)) != "u" {
		return 0
	}
	return portalVariantGetUint32(v)
}
