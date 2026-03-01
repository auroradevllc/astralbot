package eventloop

import (
	"github.com/auroradevllc/astralbot/plugins/common"
	"github.com/dop251/goja"
	log "github.com/sirupsen/logrus"
)

// CallonLoop has the same intentions as RunOnLoop, providing a way to call a specific
// Callable function via the EventLoop
func (loop *EventLoop) CallOnLoop(cb goja.Callable, thisValue goja.Value, args ...interface{}) {
	loop.addAuxJob(func() {
		var jsArgs []goja.Value

		if len(args) > 0 {
			jsArgs = make([]goja.Value, len(args))

			for i, v := range args {
				if jsVal, ok := v.(goja.Value); ok {
					jsArgs[i] = jsVal
				} else {
					jsArgs[i] = loop.vm.ToValue(v)
				}
			}
		}

		var err error

		if jsArgs != nil {
			_, err = cb(thisValue, jsArgs...)
		} else {
			_, err = cb(thisValue)
		}

		if err != nil {
			log.WithError(err).Warn("Failed to call event loop function")
			common.Throw(loop.vm, err)
		}
	})
}
