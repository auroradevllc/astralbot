package astral

import (
	"encoding/json"
	"fmt"
	"github.com/auroradevllc/astralbot/plugins/common"
	"github.com/auroradevllc/astralbot/plugins/eventloop"
	"github.com/dop251/goja"
	"github.com/iancoleman/strcase"
	"github.com/pkg/errors"
	"reflect"
	"strconv"
)

type mappedMethod struct {
	value    reflect.Value
	method   reflect.Method
	name     string
	numArgs  int
	argTypes []reflect.Type
	numRet   int
	errIndex int
}

var (
	stateMethods = make(map[string]*mappedMethod)

	guildIdType   = reflect.TypeOf(astral.NullGuildID).Kind()
	channelIdType = reflect.TypeOf(astral.NullChannelID).Kind()
	messageIdType = reflect.TypeOf(astral.NullMessageID).Kind()
	userIdType    = reflect.TypeOf(astral.NullUserID).Kind()
	emojiIdType   = reflect.TypeOf(astral.NullEmojiID).Kind()
)

func generateClientMappings() {
	reflectVal := reflect.ValueOf((*astral.Client)(nil)).Elem()

	errorT := reflect.TypeOf((*error)(nil)).Elem()

	for i := 0; i < reflectVal.NumMethod(); i++ {
		v := reflectVal.Method(i)
		methodT := v.Type()
		t := reflectVal.Type().Method(i)

		name := strcase.ToLowerCamel(t.Name)

		numArgs := methodT.NumIn()

		argTypes := make([]reflect.Type, numArgs)

		for v := 0; v < numArgs; v++ {
			argTypes[v] = methodT.In(v)
		}

		numRet := methodT.NumOut()
		errIndex := -1

		for v := 0; v < numRet; v++ {
			outT := methodT.Out(v)

			if outT == errorT {
				errIndex = v
			}
		}

		stateMethods[name] = &mappedMethod{
			method:   t,
			value:    v,
			name:     t.Name,
			numArgs:  numArgs,
			argTypes: argTypes,
			numRet:   numRet,
			errIndex: errIndex,
		}
	}
}

func stateMethod(runtime *goja.Runtime, loop *eventloop.EventLoop, method *mappedMethod) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) < method.numArgs || len(call.Arguments) > method.numArgs+1 {
			common.Throw(runtime, fmt.Errorf("invalid argument count, expected %d, got %d", method.numArgs, len(call.Arguments)-1))
		}

		callArgs := call.Arguments[0 : len(call.Arguments)-1]

		handler, ok := goja.AssertFunction(call.Argument(len(call.Arguments) - 1))

		if !ok {
			common.Throw(runtime, errors.New("no callback provided"))
		}

		go func() {
			args := make([]reflect.Value, method.numArgs)

			for i, arg := range callArgs {
				v, err := translateArg(method.argTypes[i], arg)

				if err != nil {
					common.Throw(runtime, errors.Wrap(err, "Argument error at arg "+strconv.Itoa(i)+" for method "+method.name))
				}

				args[i] = reflect.ValueOf(v)
			}

			ret := method.value.Call(args)

			jsArgs := make([]interface{}, 0)

			// Put our error first
			if method.errIndex != -1 {
				jsArgs = append(jsArgs, ret[method.errIndex].Interface())
			}

			if method.errIndex != 0 {
				ret = ret[0:method.errIndex]
			}

			for i := range ret {
				jsArgs = append(jsArgs, ret[i].Interface())
			}

			loop.CallOnLoop(handler, goja.Null(), jsArgs...)
		}()

		return goja.Null()
	}
}

func translateArg(argType reflect.Type, v goja.Value) (interface{}, error) {
	switch argType.Kind() {
	case channelIdType:
		return astral.ChannelID(v.String()), nil
	case guildIdType:
		return astral.ServerID(v.String()), nil
	case messageIdType:
		return astral.MessageID(v.String()), nil
	case userIdType:
		return astral.UserID(v.String()), nil
	case emojiIdType:
		return astral.EmojiID(v.String()), nil
	case reflect.String:
		return v.String(), nil
	default:
		// Cheap trick to assign any JS value to a struct
		var iface interface{}

		switch argType.Kind() {
		case reflect.Ptr:
			iface = reflect.New(argType.Elem()).Interface()
		default:
			iface = reflect.New(argType).Elem().Interface()
		}

		b, err := json.Marshal(v.Export())

		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(b, &iface); err != nil {
			return nil, err
		}

		return iface, nil
	}
}
