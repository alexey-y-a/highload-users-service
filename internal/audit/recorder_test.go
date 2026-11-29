package audit

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
)

func newTestLogger(buffer *bytes.Buffer) *logrus.Entry {
	log := logrus.New()
	log.SetOutput(buffer)
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetLevel(logrus.InfoLevel)

	return log.WithField("service", "test")
}

func TestRecorderWritesEvent(t *testing.T) {
	var buffer bytes.Buffer
	log := newTestLogger(&buffer)

	recorder := NewRecorder(log, 10)
	recorder.Record(Event{
		Action: ActionCreate,
		UserID: 1,
		Name:   "Alice",
		Email:  "alice@example.com",
	})
	recorder.Stop()

	output := buffer.String()
	if !strings.Contains(output, "audit event") {
		t.Fatalf("log = %q, want audit event", output)
	}
	if !strings.Contains(output, `"action":"create"`) {
		t.Fatalf("log = %q, want action create", output)
	}
	if !strings.Contains(output, `"user_id":1`) {
		t.Fatalf("log = %q, want user_id 1", output)
	}
}

func TestRecorderRejectsAfterStop(t *testing.T) {
	var buffer bytes.Buffer
	log := newTestLogger(&buffer)

	recorder := NewRecorder(log, 10)
	recorder.Stop()

	recorder.Record(Event{
		Action: ActionDelete,
		UserID: 1,
	})

	output := buffer.String()
	if !strings.Contains(output, "audit recorder is closed") {
		t.Fatalf("log = %q, want audit recorder is closed", output)
	}
}
