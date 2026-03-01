package commands

import (
	"errors"
	"fmt"
	"github.com/auroradevllc/astral/v3"
	"github.com/auroradevllc/astralbot/plugins/common"
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/auroradevllc/astralbot/plugins/modules/require"
	"github.com/dop251/goja"
	log "github.com/sirupsen/logrus"
)

func init() {
	require.RegisterNativeModule("commands", Loader)
	require.RegisterNativeModule("middleware", MiddlewareLoader)
}

func Loader(route *astral.Route, runtime *goja.Runtime, loop *eventloop.EventLoop, module *goja.Object) {
	o := module.Get("exports").(*goja.Object)

	o.Set("on", onFunc(route, runtime, loop))
	o.Set("On", onFunc(route, runtime, loop))
}

func onFunc(route *astral.Route, runtime *goja.Runtime, loop *eventloop.EventLoop) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) < 2 {
			log.Warn("Unable to register command, invalid usage!")
			common.Throw(runtime, fmt.Errorf("Invalid argument count, expected 2, got %d", len(call.Arguments)))
		}

		signature := call.Argument(0).String()

		log.WithField("signature", signature).Debug("Registering command")

		handler, ok := goja.AssertFunction(call.Argument(1))

		if !ok {
			log.WithField("signature", signature).Warn("Incorrect handler registration!")
			common.Throw(runtime, errors.New("Expecting parameter 2 to be function"))
			return goja.Null()
		}

		route := route.On(signature, func(ctx *astral.Context) {
			log.WithField("signature", signature).Debug("Calling handler via js")

			loop.RunOnLoop(func(rt *goja.Runtime) {
				ctxValue := rt.ToValue(ctx)

				_, err := handler(goja.Null(), ctxValue)

				if err != nil {
					log.WithFields(log.Fields{
						"signature": signature,
						"error":     err,
					}).Error("Error calling function")
				}
			})
		})

		return runtime.ToValue(route)
	}
}
