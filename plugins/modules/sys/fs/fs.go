package fs

import (
	"errors"
	"github.com/auroradevllc/astralbot/plugins/common"
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/auroradevllc/astralbot/plugins/modules/require"
	"github.com/auroradevllc/astralbot/plugins/modules/sys/promisify"
	"github.com/dop251/goja"
	"github.com/spf13/afero"
	"io"
	"os"
)

// Represents a file on the filesystem (from open)
type fh struct {
	file afero.File
}

func init() {
	require.RegisterNativeModule("fs", Loader)
}

func Loader(fs afero.Fs, runtime *goja.Runtime, loop *eventloop.EventLoop, module *goja.Object) {
	o := module.Get("exports").(*goja.Object)

	m := &fsModule{fs: fs, runtime: runtime, loop: loop}

	o.Set("open", promisify.Promisify(runtime, m.openFile))
	o.Set("read", promisify.Promisify(runtime, m.readFh))
	o.Set("stat", promisify.Promisify(runtime, m.statFile))
	o.Set("unlink", promisify.Promisify(runtime, m.unlinkFile))
	o.Set("readFile", promisify.Promisify(runtime, m.readFile))
	o.Set("writeFile", promisify.Promisify(runtime, m.writeFile))
}

type fsModule struct {
	fs      afero.Fs
	runtime *goja.Runtime
	loop    *eventloop.EventLoop
}

// Wrapper which replicates node's fs.open
func (m *fsModule) openFile(call goja.FunctionCall) goja.Value {
	common.RequireArguments(m.runtime, call, 3)

	path := call.Argument(0).String()

	mode := call.Argument(1).String()

	handler, ok := goja.AssertFunction(call.Argument(2))

	if !ok {
		return goja.Null()
	}

	flags := 0

	if mode == "r+" {
		flags = os.O_RDWR
	} else if mode == "r" {
		flags = os.O_RDONLY
	}

	f, err := m.fs.OpenFile(path, flags, 0666)

	if err != nil {
		m.loop.CallOnLoop(handler, goja.Null(), err)
		return goja.Undefined()
	}

	handle := &fh{f}

	m.loop.CallOnLoop(handler, goja.Null(), nil, handle)

	return goja.Undefined()
}

func (m *fsModule) readFh(call goja.FunctionCall) goja.Value {
	common.RequireArguments(m.runtime, call, 2)

	fh, ok := call.Argument(0).Export().(*fh)

	if !ok {
		common.Throw(m.runtime, errors.New("arg 0 is not a file handle"))
	}

	arg1 := call.Argument(1)

	var opts *goja.Object

	var handler goja.Callable

	if handler, ok = goja.AssertFunction(arg1); !ok {
		opts = arg1.ToObject(m.runtime)
		handler, ok = goja.AssertFunction(call.Argument(2))
	}

	if !ok {
		return goja.Null()
	}

	var bufferSize int64 = 16384

	if val := opts.Get("length"); !goja.IsUndefined(val) {
		bufferSize = val.ToInteger()
	}

	go func() {
		buf := make([]byte, bufferSize)

		read, err := fh.file.Read(buf)

		if err != nil {
			m.loop.CallOnLoop(handler, goja.Null(), err)
			return
		}

		m.loop.RunOnLoop(func(rt *goja.Runtime) {
			arrayBuffer := rt.NewArrayBuffer(buf)

			handler(goja.Null(), goja.Null(), rt.ToValue(read), rt.ToValue(arrayBuffer))
		})
	}()

	return goja.Undefined()
}

// Wrapper which implements node's fs.stat
func (m *fsModule) statFile(call goja.FunctionCall) goja.Value {
	common.RequireArguments(m.runtime, call, 2)

	path := call.Argument(0).String()

	handler, ok := goja.AssertFunction(call.Argument(1))

	if !ok {
		return goja.Null()
	}

	stat, err := m.fs.Stat(path)

	if err != nil {
		m.loop.CallOnLoop(handler, goja.Null(), err)
		return goja.Undefined()
	}

	m.loop.RunOnLoop(func(rt *goja.Runtime) {
		obj := rt.NewObject()
		obj.Set("mode", rt.ToValue(stat.Mode()))
		obj.Set("size", rt.ToValue(stat.Size()))
		obj.Set("isDirectory", func(call goja.FunctionCall) goja.Value {
			return rt.ToValue(stat.IsDir())
		})
		handler(goja.Null(), nil)
	})

	return goja.Undefined()
}

// Wrapper to implement node's fs.unlink
func (m *fsModule) unlinkFile(call goja.FunctionCall) goja.Value {
	common.RequireArguments(m.runtime, call, 2)

	path := call.Argument(0).String()

	handler, ok := goja.AssertFunction(call.Argument(1))

	if !ok {
		return goja.Null()
	}

	err := m.fs.Remove(path)

	if err != nil {
		m.loop.CallOnLoop(handler, goja.Null(), err)
		return goja.Undefined()
	}

	m.loop.CallOnLoop(handler, goja.Null(), nil)

	return goja.Undefined()
}

// Wrapper to implement node's fs.readFile
func (m *fsModule) readFile(call goja.FunctionCall) goja.Value {
	common.RequireArguments(m.runtime, call, 2)

	path := call.Argument(0).String()

	handler, ok := goja.AssertFunction(call.Argument(1))

	if !ok {
		return goja.Null()
	}

	f, err := m.fs.Open(path)

	if err != nil {
		m.loop.CallOnLoop(handler, goja.Null(), err)
		return goja.Undefined()
	}

	defer f.Close()

	b, err := io.ReadAll(f)

	if err != nil {
		m.loop.CallOnLoop(handler, goja.Null(), err)
		return goja.Undefined()
	}

	m.loop.CallOnLoop(handler, goja.Null(), goja.Null(), string(b))

	return goja.Undefined()
}

// Wrapper to implement node's fs.writeFile
func (m *fsModule) writeFile(call goja.FunctionCall) goja.Value {
	common.RequireArguments(m.runtime, call, 2)

	path := call.Argument(0).String()

	data := call.Argument(1).String()

	handler, ok := goja.AssertFunction(call.Argument(2))

	f, err := m.fs.Create(path)

	if err != nil {
		if ok {
			m.loop.CallOnLoop(handler, goja.Null(), err)
		}
		return goja.Undefined()
	}

	defer f.Close()

	f.Write([]byte(data))

	if ok {
		m.loop.CallOnLoop(handler, goja.Null(), nil)
	}

	return goja.Undefined()
}
