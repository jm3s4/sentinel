package scheduler

import "time"

// Manager manages scheduled blocking operations.
type Manager struct {
	store  Store
	ticker *time.Ticker
	stop   chan struct{}
}
