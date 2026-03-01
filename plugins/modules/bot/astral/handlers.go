package astral

import (
	"errors"
	"fmt"

	"github.com/auroradevllc/astral/v3"
	"github.com/auroradevllc/astralbot/plugins/common"
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/dop251/goja"
	log "github.com/sirupsen/logrus"
)

func onFunc(runtime *goja.Runtime, loop *eventloop.EventLoop, client astral.Client) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) < 2 {
			log.Warn("Unable to register event, invalid usage!")
			common.Throw(runtime, fmt.Errorf("Invalid argument count, expected 2, got %d", len(call.Arguments)))
		}

		event := call.Argument(0).String()

		handler, ok := goja.AssertFunction(call.Argument(1))

		if !ok {
			common.Throw(runtime, errors.New("Expecting parameter 2 to be function"))
		}

		log.WithField("event", event).Debug("Registering event handler for type")

		switch event {
		case "reaction":
			// TODO: Hook generic events
			loop.CallOnLoop(handler, nil, nil)
			/*shardManager.AddHook(func(s *state.State) {
				_ = runtime.ToValue(s)

				s.AddHandler(func(e *gateway.MessageReactionAddEvent) {
					loop.CallOnLoop(handler, stateValue, e)
				})
			})*/
		case "message":
			/*shardManager.AddHook(func(s *state.State) {
				stateValue := runtime.ToValue(s)

				s.AddHandler(func(e *gateway.MessageCreateEvent) {
					loop.CallOnLoop(handler, stateValue, e)
				})
			})*/
		default:
			common.Throw(runtime, errors.New("unsupported astral event "+event))
		}

		return goja.Null()
	}
}
