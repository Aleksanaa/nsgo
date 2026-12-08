//go:build linux && !android

package linux

import (
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// fileDragOut follows files dragged out of the app: the surface's GtkDragSource starts a drag where a press on a view whose props carry DragFiles moves past GTK's drag threshold, carrying a GdkFileList, which GTK offers other apps as text/uri-list and through the file transfer portal. It offers Copy and Link, and Move when DragFilesMove, and tells the view the action the destination took once the drag ends.
type fileDragOut struct {
	from      *view // the view a press would drag files out of, set as it goes down
	dragging  *view // the view whose files are being dragged
	cancelled bool  // the drag in progress was cancelled
}

// dragsFiles reports whether a drag on v carries files out of the app now.
func (v *view) dragsFiles() bool { return driver.DragsFiles(v.events, &v.props) }

// setupFileDrag adds the surface's drag source, which prepares a drag only from a view offering files.
func (w *window) setupFileDrag() {
	source := gtkDragSourceNew()
	gtkGestureSingleSetButton(source, 1)
	gSignalConnect(source, "prepare", cbFileDragPrepare, w.handle)
	gSignalConnect(source, "drag-cancel", cbFileDragCancel, w.handle)
	gSignalConnect(source, "drag-end", cbFileDragEnd, w.handle)
	gtkWidgetAddController(w.surface, source)
}

// prepareFileDrag returns the content a drag from the press's view carries, 0 when it drags no files: the press then stays a press or a pan.
func (w *window) prepareFileDrag(source uintptr, at driver.Point) uintptr {
	v := w.dragOut.from
	w.dragOut.from = nil
	if v == nil || v.deleted || !v.dragsFiles() {
		return 0
	}
	var files []uintptr
	for _, path := range v.props.DragFileList() {
		files = append(files, gFileNewForPath(cstr(path)))
	}
	defer func() {
		for _, f := range files {
			gObjectUnref(f)
		}
	}()
	var value gValue
	gValueInit(uintptr(unsafe.Pointer(&value)), gdkFileListGetType())
	gValueTakeBoxed(uintptr(unsafe.Pointer(&value)), gdkFileListNewFromArray(&files[0], uintptr(len(files))))
	content := gdkContentProviderNewForValue(uintptr(unsafe.Pointer(&value)))
	gValueUnset(uintptr(unsafe.Pointer(&value)))
	actions := uint32(gdkActionCopy | gdkActionLink)
	if v.props.DragFilesMove {
		actions |= gdkActionMove
	}
	gtkDragSourceSetActions(source, actions)
	// The drag takes the press: it is no press, long press or touch.
	w.cancelLongPress()
	if w.pressedDown {
		w.pressedDown = false
		w.pressEdge(driver.EventPressUp, at)
	}
	w.pressConsumed = true
	w.touch(w.fingers.Up(at))
	w.dragOut.dragging, w.dragOut.cancelled = v, false
	return content
}

// endFileDrag tells the view whose files were dragged what the destination did with them.
func (w *window) endFileDrag(drag uintptr) {
	v := w.dragOut.dragging
	cancelled := w.dragOut.cancelled
	w.dragOut.dragging, w.dragOut.cancelled = nil, false
	if v == nil || v.deleted {
		return
	}
	op := driver.DragOperationNone
	if !cancelled {
		switch action := gdkDragGetSelectedAction(drag); {
		case action&gdkActionMove != 0:
			op = driver.DragOperationMove
		case action&gdkActionCopy != 0:
			op = driver.DragOperationCopy
		case action&gdkActionLink != 0:
			op = driver.DragOperationLink
		}
	}
	w.engine.Dispatch(driver.Event{Kind: driver.EventDragFilesEnd, ID: v.id, Index: op})
}

func fileDragPrepareCallback(source uintptr, x, y float64, data uintptr) uintptr {
	w := windowOf(data)
	if w == nil || w.closing || w.ignoreTestInput() {
		return 0
	}
	return w.prepareFileDrag(source, driver.Point{X: driver.Points(x), Y: driver.Points(y)})
}

func fileDragCancelCallback(source, drag uintptr, reason int32, data uintptr) int32 {
	if w := windowOf(data); w != nil {
		w.dragOut.cancelled = true
	}
	return 0
}

func fileDragEndCallback(source, drag uintptr, deleteData int32, data uintptr) {
	if w := windowOf(data); w != nil {
		w.endFileDrag(drag)
	}
}

// GDK's other drag actions.
const (
	gdkActionMove = 2 // GDK_ACTION_MOVE
	gdkActionLink = 4 // GDK_ACTION_LINK
)

// The bindings of file drags out of the app.
var (
	gtkDragSourceNew                                   func() uintptr
	gtkDragSourceSetActions                            func(uintptr, uint32)
	gdkDragGetSelectedAction                           func(uintptr) uint32
	gdkContentProviderNewForValue                      func(uintptr) uintptr
	cbFileDragPrepare, cbFileDragCancel, cbFileDragEnd uintptr
)

// bindFileDrag registers the bindings of file drags out of the app; bind calls it.
func bindFileDrag() {
	gtk := func(fn any, name string) { purego.RegisterLibFunc(fn, gtkLib, name) }
	gtk(&gtkDragSourceNew, "gtk_drag_source_new")
	gtk(&gtkDragSourceSetActions, "gtk_drag_source_set_actions")
	gtk(&gdkDragGetSelectedAction, "gdk_drag_get_selected_action")
	gtk(&gdkContentProviderNewForValue, "gdk_content_provider_new_for_value")
	cbFileDragPrepare = newCallback(fileDragPrepareCallback)
	cbFileDragCancel = newCallback(fileDragCancelCallback)
	cbFileDragEnd = newCallback(fileDragEndCallback)
}
