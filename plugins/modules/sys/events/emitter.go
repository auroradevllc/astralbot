package events

import (
	"errors"
	"github.com/auroradevllc/astralbot/plugins/common"
	"github.com/dop251/goja"
)

func Inherits(runtime *goja.Runtime, obj *goja.Object) *Emitter {
	emitter := &Emitter{vm: runtime, this: obj}

	obj.Set("on", emitter.onFunc)

	return emitter
}

type Emitter struct {
	vm       *goja.Runtime
	this     goja.Value
	handlers map[string][]goja.Callable
}

func (e *Emitter) Emit(event string, args ...interface{}) {
	jsArgs := make([]goja.Value, len(args))

	for i, v := range args {
		if jsArg, ok := v.(goja.Value); ok {
			jsArgs[i] = jsArg
		} else {
			jsArgs[i] = e.vm.ToValue(v)
		}
	}

	if handlers, ok := e.handlers[event]; ok {
		for _, h := range handlers {
			h(e.this, jsArgs...)
		}
	}
}

func (e *Emitter) emitFunc(call goja.FunctionCall) goja.Value {
	event := call.Argument(0).String()

	eventArgs := call.Arguments[1:]

	if handlers, ok := e.handlers[event]; ok {
		for _, h := range handlers {
			h(e.this, eventArgs...)
		}
	}

	return goja.Undefined()
}

func (e *Emitter) onFunc(call goja.FunctionCall) goja.Value {
	event := call.Argument(0).String()
	handler, ok := goja.AssertFunction(call.Argument(1))

	if !ok {
		common.Throw(e.vm, errors.New("invalid arguments"))
		return goja.Undefined()
	}

	if handlers, ok := e.handlers[event]; ok {
		handlers = append(handlers, handler)
		e.handlers[event] = handlers
	} else {
		e.handlers[event] = []goja.Callable{handler}
	}

	return goja.Undefined()
}
