package export_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	exporthandler "github.com/alexey-y-a/highload-users-service/internal/handler/export"
	exportservice "github.com/alexey-y-a/highload-users-service/internal/service/export"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type fakeExporter struct {
	result exportservice.Result
	err    error
}

func (f *fakeExporter) Export(ctx context.Context) (exportservice.Result, error) {
	return f.result, f.err
}

func performRequest(t *testing.T, exporter exporthandler.Exporter) *httptest.ResponseRecorder {
	t.Helper()

	logger := logrus.New()
	logger.SetOutput(io.Discard)

	handler := exporthandler.NewHandler(exporter, logger.WithField("service", "test"))
	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	request := httptest.NewRequest(http.MethodPost, "/api/users/export", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func TestExportSuccess(t *testing.T) {
	exporter := &fakeExporter{
		result: exportservice.Result{
			Bucket: "users-export",
			Key:    "users/test.json",
			Users:  2,
		},
	}

	recorder := performRequest(t, exporter)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), `"bucket":"users-export"`) {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}

func TestExportStorageUnavailable(t *testing.T) {
	exporter := &fakeExporter{err: exportservice.ErrStorageUnavailable}

	recorder := performRequest(t, exporter)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", recorder.Code)
	}
}

func TestExportInternalError(t *testing.T) {
	exporter := &fakeExporter{err: errors.New("upload failed")}

	recorder := performRequest(t, exporter)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
}
