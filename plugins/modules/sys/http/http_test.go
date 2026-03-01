package http

import (
	"github.com/auroradevllc/astralbot/plugins/compiler"
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/auroradevllc/astralbot/plugins/modules/require"
	"github.com/dop251/goja"
	"sync"
	"testing"
)

func TestHttp(t *testing.T) {
	c := compiler.New("babel")
	vm := goja.New()

	reg := require.NewRegistry()

	loop := eventloop.NewEventLoop(vm)

	loop.Start()

	reg.Enable(vm, loop)

	wg := &sync.WaitGroup{}

	vm.Set("wg", wg)

	compiler.RunLibraries(vm)

	const SCRIPT = `
import http from 'http';

var callbackRes = null;
var joke = null;

wg.Add(2)

http.get("http://ip-api.com/json", { query: { fields: 'status' } }, (err, res) => {
    callbackRes = res;
    wg.Done()
});

http.get("https://icanhazdadjoke.com", { headers: { 'Accept': 'application/json' } }).then((res) => {
    joke = res;
    wg.Done()
});
`

	prg, _, err := c.Compile(SCRIPT, "main.js", "", "", false, compiler.CompatibilityModeExtended)

	if err != nil {
		t.Fatal("Unable to compile script", err)
	}

	_, err = vm.RunProgram(prg)

	if err != nil {
		t.Fatal(err)
	}

	wg.Wait()

	joke := vm.Get("joke")

	if goja.IsUndefined(joke) || goja.IsNull(joke) {
		t.Fatal("Unable to get joke, perhaps the request failed?", err)
	}

	jokeStatus := joke.(*goja.Object).Get("status")

	if goja.IsUndefined(jokeStatus) {
		t.Fatal("Unable to get status from joke object", err)
	}

	t.Log(jokeStatus.ToInteger())

	t.Log(joke.(*goja.Object).Get("data"))

	callbackRes := vm.Get("callbackRes")

	if goja.IsUndefined(callbackRes) || goja.IsNull(callbackRes) {
		t.Fatal("Unable to get callbackRes, perhaps the request failed?", err)
	}

	callbackResStatus := callbackRes.(*goja.Object).Get("status")

	if goja.IsUndefined(callbackResStatus) {
		t.Fatal("Unable to get status from callback object", err)
	}

	t.Log(callbackResStatus.ToInteger())
}
