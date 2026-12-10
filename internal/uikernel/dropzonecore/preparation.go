package dropzonecore

import "sync"

// PreparationBudget bounds concurrent background preparation jobs and retained
// byte reservations across dropzone instances.
type PreparationBudget struct {
	mu       sync.Mutex
	maxJobs  int
	maxBytes int64
	jobs     int
	bytes    int64
}

// NewPreparationBudget returns a PreparationBudget enforcing maxJobs and maxBytes.
func NewPreparationBudget(maxJobs int, maxBytes int64) *PreparationBudget {
	return &PreparationBudget{
		maxJobs:  maxJobs,
		maxBytes: maxBytes,
	}
}

// PreparationLease represents one admitted preparation job's byte reservation
// and cancellation channel.
type PreparationLease struct {
	budget   *PreparationBudget
	bytes    int64
	cancel   <-chan struct{}
	released bool
}

// Admit reserves one job slot and initialSize bytes. It returns nil if the
// budget is exhausted or initialSize is negative.
func (b *PreparationBudget) Admit(initialSize int64) *PreparationLease {
	if b == nil || initialSize < 0 {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.jobs >= b.maxJobs || initialSize > b.maxBytes-b.bytes {
		return nil
	}
	b.jobs++
	b.bytes += initialSize
	return &PreparationLease{budget: b, bytes: initialSize}
}

// Stats returns the currently active job count and reserved bytes.
func (b *PreparationBudget) Stats() (jobs int, reservedBytes int64) {
	if b == nil {
		return 0, 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.jobs, b.bytes
}

// SetCancel attaches the cancellation channel observed by Canceled and CancelChannel.
func (l *PreparationLease) SetCancel(ch <-chan struct{}) {
	if l != nil {
		l.cancel = ch
	}
}

// CancelChannel returns the lease's cancellation channel, or nil when unset.
func (l *PreparationLease) CancelChannel() <-chan struct{} {
	if l == nil {
		return nil
	}
	return l.cancel
}

// Reserve increases the lease's byte reservation by size. A nil lease always
// succeeds so standalone synchronous preparation remains caller-controlled.
func (l *PreparationLease) Reserve(size int64) bool {
	if l == nil || l.budget == nil {
		return true
	}
	if size < 0 {
		return false
	}
	b := l.budget
	b.mu.Lock()
	defer b.mu.Unlock()
	if l.released || size > b.maxBytes-b.bytes {
		return false
	}
	b.bytes += size
	l.bytes += size
	return true
}

// Release returns the job slot and all bytes reserved under l to the budget.
func (l *PreparationLease) Release() {
	if l == nil || l.budget == nil {
		return
	}
	b := l.budget
	b.mu.Lock()
	if !l.released {
		l.released = true
		b.jobs--
		b.bytes -= l.bytes
		l.bytes = 0
	}
	b.mu.Unlock()
}

// Canceled reports whether the lease's cancellation channel has been closed.
func (l *PreparationLease) Canceled() bool {
	if l != nil && l.cancel != nil {
		select {
		case <-l.cancel:
			return true
		default:
		}
	}
	return false
}
