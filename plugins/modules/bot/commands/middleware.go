package commands

import (
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/dop251/goja"
)

func MiddlewareLoader(runtime *goja.Runtime, loop *eventloop.EventLoop, module *goja.Object) {
	o := module.Get("exports").(*goja.Object)

	o.Set("permission", nil)
}
