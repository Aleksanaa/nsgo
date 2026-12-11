//go:build darwin

package apple

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

var httpOnce sync.Once

// EnableHTTP installs URLSession as imageload's HTTP transport and configures
// its disk cache on first use of images, audio, canvas images, custom cursors,
// or menu icons, so apps without them do not link URLSession or imageload's cache.
func EnableHTTP(cacheDir string) {
	httpOnce.Do(func() {
		if imageload.HTTP == nil {
			imageload.HTTP = httpGet
		}
		if imageload.HTTPNoRedirect == nil {
			imageload.HTTPNoRedirect = httpGetNoRedirect
		}
		if cacheDir != "" {
			imageload.UseDiskCache(cacheDir)
		}
	})
}

var urlSession struct {
	sync.Once
	id       objc.ID
	delegate objc.ID
}

var httpTasks struct {
	sync.Mutex
	byTask map[objc.ID]*httpTask
}

type httpTask struct {
	done            chan httpResult
	noRedirect      bool
	limit           int64
	resp            *imageload.Response
	body            []byte
	tooLarge        bool
	redirectStopped bool
}

func httpTaskOf(task objc.ID) *httpTask {
	httpTasks.Lock()
	t := httpTasks.byTask[task]
	httpTasks.Unlock()
	return t
}

func parseHTTPResponse(response objc.ID) *imageload.Response {
	r := &imageload.Response{Header: imageload.Header{}}
	if response == 0 || !objc.Send[bool](response, sel("respondsToSelector:"), sel("statusCode")) {
		return r
	}
	r.Status = objc.Send[int](response, sel("statusCode"))
	fields := response.Send(sel("allHeaderFields"))
	if fields == 0 {
		return r
	}
	keys := fields.Send(sel("allKeys"))
	for i := range objc.Send[uint](keys, sel("count")) {
		k := keys.Send(sel("objectAtIndex:"), i)
		r.Header.Add(GoString(k), GoString(fields.Send(sel("objectForKey:"), k)))
	}
	return r
}

const maxAppleInitCap = 4 << 20

// session is the downloads' URLSession: ephemeral, without a cache (imageload
// keeps its own under HTTP's rules), with request/resource timeouts and a data
// delegate that enforces response-body caps and skips 3xx redirect bodies for
// HTTPNoRedirect.
func session() objc.ID {
	urlSession.Do(func() {
		httpTasks.byTask = map[objc.ID]*httpTask{}
		class := RegisterClass("NsgoHTTPDelegate", Class("NSObject"),
			[]*objc.Protocol{objc.GetProtocol("NSURLSessionDataDelegate")}, []objc.MethodDef{
				{Cmd: sel("URLSession:task:willPerformHTTPRedirection:newRequest:completionHandler:"),
					Fn: func(_ objc.ID, _ objc.SEL, _, task, response, proposed, handler objc.ID) {
						t := httpTaskOf(task)
						if t != nil && t.noRedirect {
							t.resp = parseHTTPResponse(response)
							t.redirectStopped = true
							CallBlock(handler, 0)
							return
						}
						CallBlock(handler, uintptr(proposed))
					}},
				{Cmd: sel("URLSession:dataTask:didReceiveResponse:completionHandler:"),
					Fn: func(_ objc.ID, _ objc.SEL, _, task, response, handler objc.ID) {
						const cancel, allow = 0, 1 // NSURLSessionResponseDisposition
						t := httpTaskOf(task)
						if t == nil {
							CallBlock(handler, cancel)
							return
						}
						if t.resp == nil {
							t.resp = parseHTTPResponse(response)
						}
						if t.redirectStopped || (t.noRedirect && imageload.IsRedirectStatus(t.resp.Status)) {
							t.redirectStopped = true
							CallBlock(handler, cancel)
							return
						}
						if exp := objc.Send[int64](response, sel("expectedContentLength")); exp > 0 {
							initCap := min(exp, maxAppleInitCap, t.limit)
							t.body = make([]byte, 0, int(initCap))
						}
						CallBlock(handler, allow)
					}},
				{Cmd: sel("URLSession:dataTask:didReceiveData:"),
					Fn: func(_ objc.ID, _ objc.SEL, _, task, data objc.ID) {
						t := httpTaskOf(task)
						if t == nil || t.tooLarge || t.redirectStopped || data == 0 {
							return
						}
						chunkLen := int64(objc.Send[uint](data, sel("length")))
						if chunkLen == 0 {
							return
						}
						if int64(len(t.body))+chunkLen > t.limit {
							t.tooLarge = true
							t.body = nil
							task.Send(sel("cancel"))
							return
						}
						t.body = append(t.body, Bytes(data)...)
					}},
				{Cmd: sel("URLSession:task:didCompleteWithError:"),
					Fn: func(_ objc.ID, _ objc.SEL, _, task, failure objc.ID) {
						httpTasks.Lock()
						t := httpTasks.byTask[task]
						delete(httpTasks.byTask, task)
						httpTasks.Unlock()
						if t == nil {
							return
						}
						switch {
						case t.tooLarge:
							t.done <- httpResult{err: fmt.Errorf("%w (limit %d bytes)", imageload.ErrResponseTooLarge, t.limit)}
						case t.redirectStopped:
							t.done <- httpResult{resp: t.resp, skippedBody: true}
						case failure != 0:
							t.done <- httpResult{err: errors.New("apple: " + GoString(failure.Send(sel("localizedDescription"))))}
						default:
							if t.resp == nil {
								t.resp = &imageload.Response{Header: imageload.Header{}}
							}
							t.resp.Body = t.body
							t.done <- httpResult{resp: t.resp}
						}
					}},
			})
		urlSession.delegate = objc.ID(class).Send(sel("new"))
		config := objc.ID(Class("NSURLSessionConfiguration")).Send(sel("ephemeralSessionConfiguration"))
		config.Send(sel("setURLCache:"), objc.ID(0))
		config.Send(sel("setRequestCachePolicy:"), uint(1)) // NSURLRequestReloadIgnoringLocalCacheData
		config.Send(sel("setTimeoutIntervalForRequest:"), float64(imageload.HTTPReadTimeout.Seconds()))
		config.Send(sel("setTimeoutIntervalForResource:"), float64(imageload.HTTPResourceTimeout.Seconds()))
		urlSession.id = objc.ID(Class("NSURLSession")).Send(
			sel("sessionWithConfiguration:delegate:delegateQueue:"),
			config, urlSession.delegate, objc.ID(0),
		).Send(sel("retain"))
	})
	return urlSession.id
}

type httpResult struct {
	resp        *imageload.Response
	err         error
	skippedBody bool
}

// httpGet is imageload.HTTP: a data task, whose progress it reads every
// 100 ms, cancelled with ctx.
func httpGet(ctx context.Context, url string, header imageload.Header, progress imageload.Progress) (*imageload.Response, error) {
	return httpGetWith(ctx, url, header, progress, false)
}

// httpGetNoRedirect is imageload.HTTPNoRedirect: returns 3xx responses without
// following redirects or buffering redirect bodies.
func httpGetNoRedirect(ctx context.Context, url string, header imageload.Header, progress imageload.Progress) (*imageload.Response, error) {
	return httpGetWith(ctx, url, header, progress, true)
}

func httpGetWith(ctx context.Context, url string, header imageload.Header, progress imageload.Progress, noRedirect bool) (*imageload.Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sess := session()
	t := &httpTask{
		done:       make(chan httpResult, 1),
		noRedirect: noRedirect,
		limit:      imageload.DownloadLimit(),
	}
	var task objc.ID
	withPool(func() {
		u := objc.ID(Class("NSURL")).Send(sel("URLWithString:"), NSString(url))
		if u == 0 {
			return
		}
		req := objc.ID(Class("NSMutableURLRequest")).Send(sel("requestWithURL:"), u)
		for k, vs := range header {
			for _, v := range vs {
				req.Send(sel("addValue:forHTTPHeaderField:"), NSString(v), NSString(k))
			}
		}
		task = sess.Send(sel("dataTaskWithRequest:"), req).Send(sel("retain"))
		if task == 0 {
			return
		}
		httpTasks.Lock()
		httpTasks.byTask[task] = t
		httpTasks.Unlock()
		task.Send(sel("resume"))
	})
	if task == 0 {
		return nil, errors.New("apple: not a URL: " + url)
	}
	defer task.Send(sel("release"))
	var tick <-chan time.Time
	if progress != nil {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		tick = ticker.C
	}
	for {
		select {
		case r := <-t.done:
			if r.err == nil && progress != nil && !r.skippedBody {
				progress(int64(len(r.resp.Body)), expected(task))
			}
			return r.resp, r.err
		case <-ctx.Done():
			task.Send(sel("cancel"))
			<-t.done
			return nil, ctx.Err()
		case <-tick:
			if n := objc.Send[int64](task, sel("countOfBytesReceived")); n > 0 {
				progress(n, expected(task))
			}
		}
	}
}

// expected is the bytes task expects, 0 when unknown.
func expected(task objc.ID) int64 {
	return max(objc.Send[int64](task, sel("countOfBytesExpectedToReceive")), 0)
}
