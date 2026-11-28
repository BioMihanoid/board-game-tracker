package optional

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOfAndOr(t *testing.T) {
	t.Parallel()

	set := Of("value")
	var unset Value[string]

	gotSet := set.Or("default")
	gotUnset := unset.Or("default")

	assert.True(t, set.Set)
	assert.Equal(t, "value", set.Value)
	assert.Equal(t, "value", gotSet)
	assert.False(t, unset.Set)
	assert.Equal(t, "default", gotUnset)
}

func TestUnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected Value[string]
	}{
		{
			name:     "present",
			input:    `"hello"`,
			expected: Value[string]{Value: "hello", Set: true},
		},
		{
			name:     "null marks as set with zero value",
			input:    `null`,
			expected: Value[string]{Value: "", Set: true},
		},
		{
			name:     "empty string is a set zero value",
			input:    `""`,
			expected: Value[string]{Value: "", Set: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got Value[string]

			err := json.Unmarshal([]byte(tt.input), &got)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestUnmarshalJSON_NestedTypes(t *testing.T) {
	t.Parallel()

	type payload struct {
		Count  Value[int]     `json:"count"`
		Items  Value[[]int]   `json:"items"`
		Empty  Value[[]int]   `json:"empty"`
		Ptr    Value[*string] `json:"ptr"`
		Absent Value[int]     `json:"absent"`
	}

	var got payload
	input := []byte(`{"count":0,"items":[1,2],"empty":[],"ptr":null}`)

	err := json.Unmarshal(input, &got)

	require.NoError(t, err)
	assert.Equal(t, Value[int]{Value: 0, Set: true}, got.Count)
	assert.Equal(t, Value[[]int]{Value: []int{1, 2}, Set: true}, got.Items)
	assert.Equal(t, Value[[]int]{Value: []int{}, Set: true}, got.Empty)
	assert.Equal(t, Value[*string]{Value: nil, Set: true}, got.Ptr)
	assert.Equal(t, Value[int]{Set: false}, got.Absent)
}

func TestMarshalJSON(t *testing.T) {
	t.Parallel()

	value := Of(42)

	data, err := json.Marshal(value)

	require.NoError(t, err)
	assert.JSONEq(t, `42`, string(data))
}
