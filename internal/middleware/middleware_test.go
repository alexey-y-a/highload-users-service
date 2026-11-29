package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

func newTestLogger(buffer *bytes.Buffer) *logrus.Entry {
	log := logrus.New()
	log.SetOutput(buffer)
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetLevel(logrus.DebugLevel)

	return log.WithField("service", "test")
}

func TestRequestID(t *testing.T) {
	var contextID string

	handler := RequestID()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contextID = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	headerID := recorder.Header().Get(requestIDHeader)
	if headerID == "" {
		t.Fatal("X-Request-ID is empty")
	}

	if contextID != headerID {
		t.Fatalf("context ID = %q, header ID = %q", contextID, headerID)
	}

	_, err := uuid.Parse(headerID)
	if err != nil {
		t.Fatalf("X-Request-ID is not UUID: %v", err)
	}
}

func TestLogging(t *testing.T) {
	var buffer bytes.Buffer
	log := newTestLogger(&buffer)

	handler := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}),
		RequestID(),
		Logging(log),
	)

	request := httptest.NewRequest(http.MethodPost, "/api/users", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	var record map[string]any
	err := json.Unmarshal(buffer.Bytes(), &record)
	if err != nil {
		t.Fatalf("log is not JSON: %v", err)
	}

	if record["msg"] != "http request" {
		t.Fatalf("msg = %v", record["msg"])
	}
	if record["method"] != http.MethodPost {
		t.Fatalf("method = %v", record["method"])
	}
	if record["path"] != "/api/users" {
		t.Fatalf("path = %v", record["path"])
	}
	if record["status"] != float64(http.StatusCreated) {
		t.Fatalf("status = %v", record["status"])
	}
	requestID, ok := record["request_id"].(string)
	if !ok || requestID == "" {
		t.Fatalf("request_id = %v, want non-empty string", record["request_id"])
	}
}

func TestRecover(t *testing.T) {
	var buffer bytes.Buffer
	log := newTestLogger(&buffer)

	handler := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("boom")
		}),
		RequestID(),
		Logging(log),
		Recover(log),
	)

	request := httptest.NewRequest(http.MethodGet, "/panic", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}

	if !strings.Contains(recorder.Body.String(), "internal server error") {
		t.Fatalf("body = %q", recorder.Body.String())
	}

	logOutput := buffer.String()
	if !strings.Contains(logOutput, "panic recovered") {
		t.Fatalf("log = %q, want panic recovered", logOutput)
	}
	if !strings.Contains(logOutput, `"status":500`) {
		t.Fatalf("log = %q, want status 500", logOutput)
	}
}
