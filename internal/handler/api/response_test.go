package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/apperrors"
)

func decodeResponse(rec *httptest.ResponseRecorder, dst any) error {
	return json.Unmarshal(rec.Body.Bytes(), dst)
}

func TestDecodeJSON(t *testing.T) {
	t.Parallel()

	t.Run("nil body", func(t *testing.T) {
		t.Parallel()

		var dst map[string]any
		rec := httptest.NewRecorder()
		req := &http.Request{}

		err := decodeJSON(rec, req, &dst)

		assert.Error(t, err)
	})

	t.Run("empty body", func(t *testing.T) {
		t.Parallel()

		var dst map[string]any
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", "")

		err := decodeJSON(rec, req, &dst)

		assert.Error(t, err)
	})

	t.Run("unknown field", func(t *testing.T) {
		t.Parallel()

		var dst struct {
			Name string `json:"name"`
		}
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"name":"x","extra":1}`)

		err := decodeJSON(rec, req, &dst)

		assert.Error(t, err)
	})

	t.Run("body too large", func(t *testing.T) {
		t.Parallel()

		var dst struct {
			Name string `json:"name"`
		}
		rec := httptest.NewRecorder()
		body := `{"name":"` + strings.Repeat("a", 1<<20) + `"}`
		req := request(http.MethodPost, "/", body)

		err := decodeJSON(rec, req, &dst)

		assert.Error(t, err)
	})

	t.Run("valid", func(t *testing.T) {
		t.Parallel()

		var dst struct {
			Name string `json:"name"`
		}
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"name":"x"}`)

		err := decodeJSON(rec, req, &dst)

		require.NoError(t, err)
		assert.Equal(t, "x", dst.Name)
	})
}

func TestWriteServiceError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "validation", err: apperrors.ErrValidation, status: http.StatusBadRequest},
		{name: "wrapped validation", err: wrapValidation(), status: http.StatusBadRequest},
		{name: "forbidden", err: apperrors.ErrForbidden, status: http.StatusForbidden},
		{name: "not found", err: apperrors.ErrNotFound, status: http.StatusNotFound},
		{name: "internal", err: assert.AnError, status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()

			writeServiceError(rec, tt.err)

			var resp errorResponse
			err := decodeResponse(rec, &resp)

			require.NoError(t, err)
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))
			assert.NotEmpty(t, resp.Error)
		})
	}
}

func wrapValidation() error {
	return &wrappedError{err: apperrors.ErrValidation}
}

type wrappedError struct {
	err error
}

func (e *wrappedError) Error() string { return "wrapped: " + e.err.Error() }
func (e *wrappedError) Unwrap() error { return e.err }

func TestWriteJSON(t *testing.T) {
	t.Parallel()

	t.Run("with data", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		status := http.StatusTeapot
		data := map[string]string{"status": "ok"}

		writeJSON(rec, status, data)

		assert.Equal(t, http.StatusTeapot, rec.Code)
		assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
	})

	t.Run("nil data", func(t *testing.T) {
		t.Parallel()

		rec := httptest.NewRecorder()
		status := http.StatusNoContent

		writeJSON(rec, status, nil)

		assert.Equal(t, http.StatusNoContent, rec.Code)
		assert.Empty(t, rec.Body.String())
	})
}
