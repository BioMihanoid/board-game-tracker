// Package optional provides a generic value that distinguishes
// "field was not provided" from "field was provided with a zero value".
package optional

import (
	"bytes"
	"encoding/json"
)

// Value wraps a value and tracks whether it was explicitly set.
type Value[T any] struct {
	Value T
	Set   bool
}

// Of returns a Value marked as set.
func Of[T any](value T) Value[T] {
	return Value[T]{Value: value, Set: true}
}

// Or returns the wrapped value or def when the value was not set.
func (v Value[T]) Or(def T) T {
	if v.Set {
		return v.Value
	}

	return def
}

// UnmarshalJSON implements json.Unmarshaler. It marks the value as set even
// for an explicit null, which allows clearing nullable fields via PATCH.
func (v *Value[T]) UnmarshalJSON(data []byte) error {
	v.Set = true

	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		var zero T
		v.Value = zero

		return nil
	}

	return json.Unmarshal(data, &v.Value)
}

// MarshalJSON implements json.Marshaler.
func (v Value[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.Value)
}
