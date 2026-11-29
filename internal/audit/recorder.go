package audit

import (
	"sync"
	"time"

	"github.com/alexey-y-a/highload-users-service/internal/logger"
	"github.com/sirupsen/logrus"
)

type Recorder struct {
	log    *logrus.Entry
	events chan Event
	done   chan struct{}
	mu     sync.RWMutex
	closed bool
}

func NewRecorder(log *logrus.Entry, bufferSize int) *Recorder {
	if bufferSize < 0 {
		bufferSize = 0
	}

	recorder := &Recorder{
		log:    log,
		events: make(chan Event, bufferSize),
		done:   make(chan struct{}),
	}

	go recorder.run()

	return recorder
}

func (r *Recorder) Record(event Event) {
	if event.At.IsZero() {
		event.At = time.Now()
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.closed {
		r.log.WithFields(logger.Fields{
			"action":  event.Action,
			"user_id": event.UserID,
		}).Warn("audit recorder is closed")
		return
	}

	select {
	case r.events <- event:
	default:
		r.log.WithFields(logger.Fields{
			"action":  event.Action,
			"user_id": event.UserID,
		}).Warn("audit queue is full, event dropped")
	}
}

func (r *Recorder) Stop() {
	r.mu.Lock()

	if r.closed {
		r.mu.Unlock()
		return
	}

	r.closed = true
	close(r.events)
	r.mu.Unlock()

	<-r.done
}

func (r *Recorder) run() {
	defer close(r.done)

	for event := range r.events {
		r.log.WithFields(logger.Fields{
			"action":     event.Action,
			"user_id":    event.UserID,
			"name":       event.Name,
			"email":      event.Email,
			"event_time": event.At.Format(time.RFC3339),
		}).Info("audit event")
	}
}
