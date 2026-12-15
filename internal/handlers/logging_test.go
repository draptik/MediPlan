package handlers

import (
	"bytes"
	"errors"
	"log"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/draptik/mediplan/internal/view"
)

// captureLog redirects the standard logger into a buffer for the test's
// duration. It swaps global state, so tests using it must not run in parallel.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	prevOutput, prevFlags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevOutput)
		log.SetFlags(prevFlags)
	})

	return &buf
}

// failingWriter is a ResponseWriter whose body writes fail, as when the client
// has gone away mid-response.
type failingWriter struct {
	*httptest.ResponseRecorder
}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("connection reset")
}

func TestWriteHealth_LogsWriteFailure(t *testing.T) {
	logs := captureLog(t)

	writeHealth(failingWriter{httptest.NewRecorder()}, 200, healthResponse{Status: "ok"})

	if !strings.Contains(logs.String(), "failed to encode response") {
		t.Errorf("log = %q, want an encode failure", logs.String())
	}
}

func TestWriteHealth_DoesNotLogOnSuccess(t *testing.T) {
	logs := captureLog(t)

	writeHealth(httptest.NewRecorder(), 200, healthResponse{Status: "ok"})

	if logs.Len() != 0 {
		t.Errorf("log = %q, want nothing logged", logs.String())
	}
}

func TestRender_LogsWriteFailure(t *testing.T) {
	t.Chdir("../..")
	logs := captureLog(t)

	render(failingWriter{httptest.NewRecorder()}, "login", view.LoginFormView{})

	if !strings.Contains(logs.String(), "render login: write response") {
		t.Errorf("log = %q, want a write failure", logs.String())
	}
}

func TestRender_DoesNotLogOnSuccess(t *testing.T) {
	t.Chdir("../..")
	logs := captureLog(t)

	render(httptest.NewRecorder(), "login", view.LoginFormView{})

	if logs.Len() != 0 {
		t.Errorf("log = %q, want nothing logged", logs.String())
	}
}
