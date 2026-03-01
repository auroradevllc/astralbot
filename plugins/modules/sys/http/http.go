package http

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/auroradevllc/astralbot/plugins/common"
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/auroradevllc/astralbot/plugins/modules/require"
	"github.com/auroradevllc/astralbot/plugins/modules/sys/promisify"
	"github.com/dop251/goja"
	log "github.com/sirupsen/logrus"
)

var (
	client *http.Client

	supportedMethods = []string{
		http.MethodHead,
		http.MethodGet,
		http.MethodPost,
		http.MethodPatch,
		http.MethodDelete,
	}
)

func init() {
	require.RegisterNativeModule("http", Loader)

	client = &http.Client{
		Timeout: 30 * time.Second,
	}
}

func Loader(runtime *goja.Runtime, loop *eventloop.EventLoop, module *goja.Object) {
	o := module.Get("exports").(*goja.Object)

	for _, method := range supportedMethods {
		o.Set(strings.ToLower(method), promisify.Promisify(runtime, newHttpRequest(runtime, loop, method)))
	}
}

type httpRequest struct {
	runtime      *goja.Runtime
	loop         *eventloop.EventLoop
	call         goja.FunctionCall
	handler      goja.Callable
	args         *goja.Object
	errorHandler goja.Value
	response     *http.Response

	method string
	stream bool
}

// Run an http request
func (r *httpRequest) do() {
	u, err := url.Parse(r.call.Argument(0).String())

	if err != nil {
		r.error(err)
		return
	}

	header := make(http.Header)

	var body io.Reader

	// Handle arguments
	if r.args != nil {
		streamVal := r.args.Get("stream")

		if streamVal != nil {
			r.stream = streamVal.ToBoolean()
		}

		queryVal := r.args.Get("query")

		if queryVal != nil {
			v := valueToUrlValues(queryVal)

			if v != nil {
				u.RawQuery = v.Encode()
			}
		}

		if r.method == http.MethodPost || r.method == http.MethodPut || r.method == http.MethodPatch {
			body = r.constructBody(header)
		}

		r.populateHeaders(header)
	}

	req, err := http.NewRequest(r.method, u.String(), body)

	if err != nil {
		return
	}

	req.Header = header

	go r.send(req)
}

func (r *httpRequest) populateHeaders(header http.Header) {
	headers := r.args.Get("headers")

	if headers != nil {
		headersObj := headers.(*goja.Object)

		keys := headersObj.Keys()

		for _, key := range keys {
			v := headersObj.Get(key)

			switch e := v.Export().(type) {
			case string:
				header.Set(key, e)
			case bool:
				header.Set(key, strconv.FormatBool(e))
			case int:
			case int64:
				header.Set(key, strconv.FormatInt(int64(e), 10))
			}
		}
	}
}

func (r *httpRequest) constructBody(header http.Header) io.Reader {
	var body io.Reader

	// Parse JSON into body

	jsonVal := r.args.Get("json")

	if jsonVal != nil {
		json := r.runtime.Get("JSON").(*goja.Object)

		stringify, _ := goja.AssertFunction(json.Get("stringify"))

		str, err := stringify(goja.Null(), jsonVal)

		if err != nil {
			return nil
		}

		s := str.String()

		header.Set("Content-Type", "application/json")
		header.Set("Content-Length", strconv.Itoa(len(s)))

		body = strings.NewReader(s)
	}

	// Otherwise, check for raw string or object for form

	bodyVal := r.args.Get("body")

	if bodyVal != nil {
		var s string

		if obj, ok := bodyVal.(*goja.Object); ok {
			v := valueToUrlValues(obj)

			header.Set("Content-Type", "application/x-www-form-urlencoded")

			s = v.Encode()
		} else {
			s = bodyVal.String()
		}

		header.Set("Content-Length", strconv.Itoa(len(s)))
		body = strings.NewReader(s)
	}

	return body
}

func (r *httpRequest) error(err error) {
	callable, ok := goja.AssertFunction(r.errorHandler)

	if !ok {
		return
	}

	callable(goja.Null(), r.runtime.ToValue(err.Error()))
}

func (r *httpRequest) send(req *http.Request) {
	var err error

	log.WithFields(log.Fields{
		"method":  r.method,
		"url":     req.URL,
		"headers": req.Header,
	}).Debug("Executing http request")

	r.response, err = client.Do(req)

	if err != nil {
		log.WithError(err).Info("Request error")
		r.error(err)
		return
	}

	if r.handler != nil {
		if r.loop != nil {
			r.loop.CallOnLoop(r.handler, goja.Null(), goja.Null(), r.constructDataResponse())
		} else {
			r.handler(goja.Null(), goja.Null(), r.constructDataResponse())
		}
	}
}

func (r *httpRequest) constructDataResponse() goja.Value {
	if r.response == nil {
		return goja.Null()
	}

	defer r.response.Body.Close()

	b, err := io.ReadAll(r.response.Body)

	if err != nil {
		r.error(err)
		return nil
	}

	var v goja.Value

	contentType, _, err := mime.ParseMediaType(r.response.Header.Get("Content-Type"))

	if err != nil {
		r.error(err)
		return nil
	}

	// Automatically parse out JSON content types
	switch contentType {
	case "application/json":
		var val interface{}

		err = json.Unmarshal(b, &val)

		if err != nil {
			r.error(err)
			return nil
		}

		v = r.runtime.ToValue(val)
	default:
		v = r.runtime.ToValue(string(b))
	}

	val := responseToObject(r.runtime, r.response)

	val.Set("data", v)

	return val
}

// Create an object with the response's fields set.
func responseToObject(runtime *goja.Runtime, res *http.Response) *goja.Object {
	obj := runtime.NewObject()

	obj.Set("status", res.StatusCode)

	headerObj := runtime.NewObject()

	for k, v := range res.Header {
		headerObj.Set(k, v[0])
	}

	obj.Set("headers", headerObj)

	return obj
}

// Transform an otto value to url.Values to be encoded
func valueToUrlValues(val goja.Value) (v url.Values) {
	v = url.Values{}

	obj := val.(*goja.Object)

	for _, k := range obj.Keys() {
		v.Set(k, obj.Get(k).String())
	}

	return
}

var (
	ErrInvalidParameters = errors.New("invalid function parameters")
)

// Create a new http request
func newHttpRequest(runtime *goja.Runtime, loop *eventloop.EventLoop, method string) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		r := &httpRequest{
			runtime: runtime,
			loop:    loop,
			call:    call,
			method:  method,
		}

		var isHandler bool

		r.handler, isHandler = goja.AssertFunction(call.Argument(1))

		if !isHandler && len(call.Arguments) > 2 {
			if obj, ok := call.Argument(1).(*goja.Object); ok {
				r.args = obj
			} else {
				common.Throw(runtime, ErrInvalidParameters)
				return goja.Undefined()
			}

			r.handler, isHandler = goja.AssertFunction(call.Argument(2))

			if !isHandler {
				common.Throw(runtime, ErrInvalidParameters)
				return goja.Undefined()
			}
		} else {
			if obj, ok := call.Argument(1).(*goja.Object); ok {
				r.args = obj
			} else {
				common.Throw(runtime, ErrInvalidParameters)
				return goja.Undefined()
			}
		}

		r.do()

		return goja.Undefined()
	}
}
