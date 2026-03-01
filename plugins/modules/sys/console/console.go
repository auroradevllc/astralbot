package console

import (
	"github.com/dop251/goja"
	log "github.com/sirupsen/logrus"
)

func Loader(runtime *goja.Runtime) *goja.Object {
	o := runtime.NewObject()

	o.Set("log", logFunc(log.InfoLevel))

	for _, level := range log.AllLevels {
		o.Set(level.String(), logFunc(level))
	}

	return o
}

func logFunc(level log.Level) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		params := make([]interface{}, len(call.Arguments))

		for i, arg := range call.Arguments {
			params[i] = arg.Export()
		}

		log.StandardLogger().Log(level, params...)

		return goja.Null()
	}
}
