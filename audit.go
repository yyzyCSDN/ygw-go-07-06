package pluginsandbox

import (
	"sync"
	"time"
)

type AuditEvent struct {
	Plugin   string
	Success  bool
	At       time.Time
	Duration time.Duration
}

type AuditLog struct {
	mu          sync.RWMutex
	events      []AuditEvent
	subscribers []func(AuditEvent)
}

func (a *AuditLog) Append(event AuditEvent) {
	a.mu.Lock()
	a.events = append(a.events, event)
	subscribers := append([]func(AuditEvent){}, a.subscribers...)
	a.mu.Unlock()
	for _, notify := range subscribers {
		notify(event)
	}
}

func (a *AuditLog) Subscribe(notify func(AuditEvent)) {
	if notify == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.subscribers = append(a.subscribers, notify)
}

func (a *AuditLog) Snapshot() []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return append([]AuditEvent(nil), a.events...)
}
