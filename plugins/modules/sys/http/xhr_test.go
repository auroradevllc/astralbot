package http

import (
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/auroradevllc/astralbot/plugins/modules/sys/console"
	"github.com/dop251/goja"
	"net/http"
	"testing"
)

func TestNewXMLHttpRequest(t *testing.T) {
	vm := goja.New()

	loop := eventloop.NewEventLoop(vm)

	vm.Set("XMLHttpRequest", XHRLoader(loop, vm))
	vm.Set("console", console.Loader(vm))

	loop.Run(func(rt *goja.Runtime) {
		_, err := rt.RunString(`
var xhr = new XMLHttpRequest();

xhr.onload = function() {
    console.log('Loaded ' + this.statusText + ", length: " + this.getResponseHeader('Content-Length'));
};

xhr.onreadystatechange = function() {
    console.log('Ready state: ' + this.readyState);
};

xhr.onerror = function(err) {
    console.log('Error: ' + err);
};

xhr.open('GET', 'http://ip-api.com/json', false);
xhr.send();
`)

		if err != nil {
			t.Fatal("error executing:", err)
		}
	})

	var err error

	xhr := vm.Get("xhr")

	if goja.IsUndefined(xhr) {
		t.Fatal("No xhr:", err)
	}

	xhrObj := xhr.(*goja.Object)

	statusCodeVal := xhrObj.Get("status")

	if goja.IsUndefined(statusCodeVal) {
		t.Fatal("Unable to get status code:", err)
	}

	statusCode := statusCodeVal.ToInteger()

	if statusCode != http.StatusOK {
		t.Fatal("Unexpected status code:", err)
	}

	responseText := xhrObj.Get("responseText")

	if goja.IsUndefined(responseText) {
		t.Fatal("Unable to get response text, value undefined")
	}

	if responseText.String() == "" {
		t.Fatal("Empty response text!")
	}
}
