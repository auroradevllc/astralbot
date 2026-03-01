package utils

import (
	"github.com/dop251/goja"
	"reflect"
	"strings"
)

func MapToObject(runtime *goja.Runtime, v interface{}) goja.Value {
	val := reflect.ValueOf(v)

	if val.Kind() == reflect.Ptr {
		val = reflect.Indirect(val)
	}

	switch val.Kind() {
	// Map structs using 'json' keys
	case reflect.Struct:
		obj := runtime.NewObject()

		for i := 0; i < val.Type().NumField(); i++ {
			t := val.Type().Field(i)
			fieldName := t.Name

			if jsonTag := t.Tag.Get("json"); jsonTag != "" && jsonTag != "-" {
				if commaIdx := strings.Index(jsonTag, ","); commaIdx > 0 {
					fieldName = jsonTag[:commaIdx]
				}
			}

			obj.Set(fieldName, MapToObject(runtime, val.Field(i).Interface()))
		}

		return obj
	default:
		return runtime.ToValue(v)
	}
}
