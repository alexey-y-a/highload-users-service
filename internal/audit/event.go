package audit

import (
	"time"
)

const (
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
)

type Event struct {
	Action string
	UserID int64
	Name   string
	Email  string
	At     time.Time
}
