package promisify

import (
	"errors"
	"github.com/auroradevllc/astralbot/plugins/common"
	"github.com/dop251/goja"
)

var (
	ErrNoPromisify = errors.New("promisify not loaded")
)

func Promisify(vm *goja.Runtime, value interface{}) goja.Value {
	promisify, ok := goja.AssertFunction(vm.Get("promisify"))

	if !ok {
		common.Throw(vm, ErrNoPromisify)
	}

	p, err := promisify(goja.Null(), vm.ToValue(value))

	if err != nil {
		common.Throw(vm, err)
	}

	return p
}
