package optional

import (
	"bytes"
	"encoding/json"
)

type Value[T any] struct {
	Value T
	Set   bool
}

func Of[T any](value T) Value[T] {
	return Value[T]{Value: value, Set: true}
}

func (v Value[T]) Or(def T) T {
	if v.Set {
		return v.Value
	}

	return def
}

func (v *Value[T]) UnmarshalJSON(data []byte) error {
	v.Set = true

	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		var zero T
		v.Value = zero

		return nil
	}

	return json.Unmarshal(data, &v.Value)
}

func (v Value[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.Value)
}
