package common

import (
	"fmt"

	"github.com/dop251/goja"
)

// Throw will throw a JS error; avoids re-wrapping GoErrors.
func Throw(rt *goja.Runtime, err error) {
	if e, ok := err.(*goja.Exception); ok {
		panic(e)
	}
	panic(rt.NewGoError(err))
}

// RequireArguments throws a JS error when we don't have enough arguments to a function call.
func RequireArguments(rt *goja.Runtime, call goja.FunctionCall, numArgs int) {
	if len(call.Arguments) < numArgs {
		Throw(rt, fmt.Errorf("function expects %d arguments, got %d", numArgs, len(call.Arguments)))
	}
}
