package appvalue

import (
	"reflect"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

var unmarshalers = make(map[reflect.Type]reflect.Value)

// RegisterUnmarshaler registers an unmarshaler for an interface.
//
// With this, Unmarshal can unmarshal a value into an interface of type T.
//
// The function provided must be of the form:
//
//	func(javascriptValue app.Value) (T, error)
func RegisterUnmarshaler[T any](unmarshaler func(app.Value) (T, error)) {
	unmarshalers[reflect.TypeFor[T]()] = reflect.ValueOf(unmarshaler)
}
