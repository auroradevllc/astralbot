package http

import (
	"bytes"
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/dop251/goja"
	log "github.com/sirupsen/logrus"
	"io"
	"net/http"
	"strings"
)

const (
	XHRUnsent = iota
	XHROpened
	XHRHeadersReceived
	XHRLoading
	XHRDone
)

const (
	ResponseTypeJson = "json"
)

func XHRLoader(loop *eventloop.EventLoop, runtime *goja.Runtime) func(call goja.ConstructorCall) *goja.Object {
	return func(call goja.ConstructorCall) *goja.Object {
		xhr := &XMLHttpRequest{
			runtime: runtime,
			loop:    loop,
			client:  client,
			headers: make(http.Header),
			thisObj: call.This,
		}

		// Properties
		call.This.Set("readyState", XHRUnsent)

		// Functions
		call.This.Set("open", xhr.open)
		call.This.Set("send", xhr.send)
		call.This.Set("addEventListener", xhr.addEventListener)
		call.This.Set("setRequestHeader", xhr.setRequestHeader)
		call.This.Set("getResponseHeader", xhr.getResponseHeader)

		return nil
	}
}

type XMLHttpRequest struct {
	client  *http.Client
	loop    *eventloop.EventLoop
	runtime *goja.Runtime

	method  string
	url     string
	async   bool
	headers http.Header

	thisObj *goja.Object
	req     *http.Request
	res     *http.Response

	eventListeners map[string][]goja.Callable
}

// JavaScript: XMLHttpRequest#addEventListener
func (r *XMLHttpRequest) addEventListener(call goja.FunctionCall) goja.Value {
	name := call.Argument(0).String()

	fn, ok := goja.AssertFunction(call.Argument(1))

	if !ok {
		return goja.Undefined()
	}

	if r.eventListeners == nil {
		r.eventListeners = make(map[string][]goja.Callable)
	}

	if l, exists := r.eventListeners[name]; exists {
		l = append(l, fn)
	} else {
		r.eventListeners[name] = []goja.Callable{fn}
	}

	return goja.Undefined()
}

// JavaScript: XMLHttpRequest#readyState
func (r *XMLHttpRequest) setReadyState(readyState int) {
	r.thisObj.Set("readyState", readyState)

	r.loop.RunOnLoop(func(runtime *goja.Runtime) {
		r.callEventListener(runtime, r.thisObj, "readyStateChange")
	})
}

// JavaScript: XMLHttpRequest#open
func (r *XMLHttpRequest) open(call goja.FunctionCall) goja.Value {
	r.method = call.Argument(0).String()
	r.url = call.Argument(1).String()

	async := call.Argument(2)

	if !goja.IsUndefined(async) {
		r.async = async.ToBoolean()
	} else {
		r.async = true
	}

	r.thisObj.Set("readyState", XHROpened)

	return goja.Undefined()
}

// JavaScript: XMLHttpRequest#setRequestHeader
func (r *XMLHttpRequest) setRequestHeader(call goja.FunctionCall) goja.Value {
	r.headers.Set(call.Argument(0).String(), call.Argument(1).String())
	return goja.Undefined()
}

// JavaScript: XMLHttpRequest#getResponseHeader
func (r *XMLHttpRequest) getResponseHeader(call goja.FunctionCall) goja.Value {
	if r.res == nil {
		return goja.Null()
	}

	name := call.Argument(0).String()

	return r.runtime.ToValue(r.res.Header.Get(name))
}

// Called to actually perform a request, either async or sync
func (r *XMLHttpRequest) doRequest() {
	var err error

	r.res, err = r.client.Do(r.req)

	if err != nil {
		r.loop.RunOnLoop(func(runtime *goja.Runtime) {
			r.callEventListener(runtime, r.thisObj, "error", err)
		})
		return
	}

	defer r.res.Body.Close()

	// Set headers received
	r.setReadyState(XHRHeadersReceived)

	r.thisObj.Set("status", r.res.StatusCode)
	r.thisObj.Set("statusText", r.res.Status)

	r.setReadyState(XHRLoading)

	buf := new(bytes.Buffer)

	b := make([]byte, 1024)

	for {
		n, err := r.res.Body.Read(b)

		if n > 0 {
			buf.Write(b[:n])

			r.thisObj.Set("responseText", buf.String())
		}

		if err == io.EOF {
			break
		}
	}

	responseType := r.thisObj.Get("responseType")

	if responseType != nil && !goja.IsUndefined(responseType) {
		switch responseType.String() {
		case ResponseTypeJson:
			json := r.runtime.Get("JSON").(*goja.Object)

			parse, _ := goja.AssertFunction(json.Get("parse"))

			res, err := parse(goja.Null(), r.runtime.ToValue(buf.String()))

			if err != nil {
				return
			}

			r.thisObj.Set("response", res)
		}
	}

	r.setReadyState(XHRDone)

	r.loop.RunOnLoop(func(runtime *goja.Runtime) {
		r.callEventListener(runtime, r.thisObj, "load")
	})
}

// Called to perform/send a request
func (r *XMLHttpRequest) send(call goja.FunctionCall) goja.Value {
	var body io.Reader

	bodyJs := call.Argument(0)

	if !goja.IsUndefined(bodyJs) {
		body = strings.NewReader(bodyJs.String())
	}

	log.WithFields(log.Fields{
		"method": r.method,
		"url":    r.url,
		"async":  r.async,
	}).Debug("creating request")

	var err error

	r.req, err = http.NewRequest(r.method, r.url, body)

	if err != nil {
		r.loop.RunOnLoop(func(runtime *goja.Runtime) {
			r.callEventListener(runtime, call.This, "error", err)
		})
		return goja.Undefined()
	}

	r.req.Header = r.headers

	if r.async {
		go r.doRequest()
	} else {
		r.doRequest()
	}

	return goja.Undefined()
}

// Internal function to call an event listener (either via on* or registered via addEventListener)
func (r *XMLHttpRequest) callEventListener(runtime *goja.Runtime, this goja.Value, name string, args ...interface{}) {
	obj := this.(*goja.Object)

	gojaArgs := make([]goja.Value, len(args))

	for i := range args {
		gojaArgs[i] = runtime.ToValue(args[i])
	}

	handler := obj.Get("on" + strings.ToLower(name))

	if handler != nil {
		if c, ok := goja.AssertFunction(handler); ok {
			c(this, gojaArgs...)
		}
	}

	if r.eventListeners == nil {
		return
	}

	if l, exists := r.eventListeners[name]; exists {
		for _, fn := range l {
			fn(this, gojaArgs...)
		}
	}
}
