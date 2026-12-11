package appvalue

import (
	"fmt"
	"log/slog"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func init() {
	RegisterUnmarshaler(UnmarshalAny)
}

// UnmarshalAny unmarshals a javascript value into an any.
func UnmarshalAny(javascriptValue app.Value) (any, error) {
	if debug {
		slog.Debug("parseValue: Target is an any.", "javascriptValue", javascriptValue)
	}

	nativePropertyValue, err := valueToNative(javascriptValue)
	if err != nil {
		return nil, fmt.Errorf("failed to convert javascript value to native: %w", err)
	}
	return nativePropertyValue, nil
}
