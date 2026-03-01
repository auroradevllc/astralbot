package buffer

import "github.com/dop251/goja"

type Buffer []byte

func Loader(runtime *goja.Runtime) *goja.Object {
	obj := runtime.NewObject()

	obj.Set("alloc", bufferAlloc(runtime))

	return obj
}

func FromArrayBuffer(runtime *goja.Runtime, buffer goja.ArrayBuffer) *goja.Object {
	obj := runtime.NewObject()

	bufferVal := runtime.ToValue(buffer)

	obj.Set("buffer", bufferVal)
	obj.Set("length", runtime.ToValue(len(buffer.Bytes())))
	obj.Set("offset", runtime.ToValue(0))

	return obj
}

func bufferAlloc(runtime *goja.Runtime) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		size := call.Argument(0).ToInteger()

		buf := runtime.NewArrayBuffer(make([]byte, size))

		return runtime.ToValue(buf)
	}
}
