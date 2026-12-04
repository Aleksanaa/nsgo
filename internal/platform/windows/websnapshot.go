//go:build windows

package windows

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webSnapshotRequest is a WebSnapshot command's Data as the web view keeps it until its controller exists.
type webSnapshotRequest struct {
	count uint32
	opts  driver.WebSnapshot
}

// answer dispatches a request's answer, which no event mask holds back.
func (wv *webView) answer(e driver.Event) {
	if wv.dispatch != nil {
		wv.dispatch(e)
		return
	}
	wv.w.engine.Dispatch(e)
}

// snapshot renders the page through the DevTools protocol's Page.captureScreenshot, at the window's scale: its viewport, or with FullPage the whole document, which captureBeyondViewport lays out past the viewport. WebView2 renders only a page it shows, so a view NSGo hides, one with no size or outside its window's visible part, answers with an error rather than waiting for a frame that never comes.
func (wv *webView) snapshot(req *webSnapshotRequest) {
	fail := func(err error) { wv.answer(driver.CaptureResult(req.count, nil, err)) }
	if !wv.shown {
		fail(errors.New("windows: WebView2 renders only a web view it shows"))
		return
	}
	capture := func(params string) {
		wv.devTools("Page.captureScreenshot", params, "render its page", func(data string, err error) {
			if err != nil {
				fail(err)
				return
			}
			var shot struct {
				Data string `json:"data"`
			}
			if err := json.Unmarshal([]byte(data), &shot); err != nil {
				fail(err)
				return
			}
			png, err := base64.StdEncoding.DecodeString(shot.Data)
			if err != nil {
				fail(err)
				return
			}
			wv.answer(driver.CaptureResult(req.count, png, nil))
		})
	}
	if !req.opts.FullPage {
		capture(`{"format":"png"}`)
		return
	}
	wv.devTools("Page.getLayoutMetrics", "{}", "measure its page", func(data string, err error) {
		if err != nil {
			fail(err)
			return
		}
		size, err := cssContentSize(data)
		if err != nil {
			fail(err)
			return
		}
		capture(fmt.Sprintf(`{"format":"png","captureBeyondViewport":true,"clip":{"x":0,"y":0,"width":%g,"height":%g,"scale":1}}`, size.Width, size.Height))
	})
}

// cssContentSize reads the document's size in CSS pixels from Page.getLayoutMetrics's answer.
func cssContentSize(metrics string) (driver.Size, error) {
	var m struct {
		CSS struct {
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
		} `json:"cssContentSize"`
	}
	if err := json.Unmarshal([]byte(metrics), &m); err != nil {
		return driver.Size{}, err
	}
	if m.CSS.Width <= 0 || m.CSS.Height <= 0 {
		return driver.Size{}, errors.New("windows: the web view's page has no size")
	}
	return driver.Size{Width: driver.Points(m.CSS.Width), Height: driver.Points(m.CSS.Height)}, nil
}
