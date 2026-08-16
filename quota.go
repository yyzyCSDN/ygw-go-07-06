package pluginsandbox

import "sync"

// Quota limits concurrent invocations without coupling handlers together.
type Quota struct {
	mu     sync.Mutex
	active int
	limit  int
}

func NewQuota(limit int) *Quota { return &Quota{limit: limit} }

func (q *Quota) Acquire() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.limit <= 0 || q.active >= q.limit {
		return ErrQuotaExceeded
	}
	q.active++
	return nil
}

func (q *Quota) Release() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.active > 0 {
		q.active--
	}
}

func (q *Quota) Active() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.active
}
