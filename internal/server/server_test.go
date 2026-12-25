package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	agricoladbserver "github.com/AgricolaDevJP/agricoladb-server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetVersionJSON(t *testing.T) {
	originalVersion, originalCommit := agricoladbserver.Version, agricoladbserver.Commit
	originalDate, originalBuiltBy := agricoladbserver.Date, agricoladbserver.BuiltBy
	t.Cleanup(func() {
		agricoladbserver.Version, agricoladbserver.Commit = originalVersion, originalCommit
		agricoladbserver.Date, agricoladbserver.BuiltBy = originalDate, originalBuiltBy
	})

	agricoladbserver.Version = "v1.2.3"
	agricoladbserver.Commit = "abcdef0"
	agricoladbserver.Date = "2026-12-26"
	agricoladbserver.BuiltBy = "goreleaser"

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/version.json", nil)

	(&Server{}).getVersionJSON().ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))

	var got map[string]string
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &got))
	want := map[string]string{
		"version": "v1.2.3",
		"commit":  "abcdef0",
		"date":    "2026-12-26",
		"buildBy": "goreleaser",
	}
	assert.Equal(t, want, got)
}
