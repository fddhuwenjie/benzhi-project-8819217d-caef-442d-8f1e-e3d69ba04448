package application

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrMailboxOverloaded = errors.New("案件命令邮箱已满")
var ErrServiceClosed = errors.New("应用服务已关闭")

type job struct {
	ctx  context.Context
	fn   func() (CommandResult, error)
	done chan jobResult
}
type jobResult struct {
	result CommandResult
	err    error
}
type executor struct {
	caseID string
	queue  chan job
	stop   chan struct{}
}
type mailboxManager struct {
	mu       sync.Mutex
	boxes    map[string]*executor
	capacity int
	idle     time.Duration
	closed   bool
	wg       sync.WaitGroup
}

func newMailboxManager(capacity int, idle time.Duration) *mailboxManager {
	if capacity < 1 {
		capacity = 16
	}
	return &mailboxManager{boxes: map[string]*executor{}, capacity: capacity, idle: idle}
}

func (m *mailboxManager) submit(ctx context.Context, caseID string, fn func() (CommandResult, error)) (CommandResult, error) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return CommandResult{}, ErrServiceClosed
	}
	box := m.boxes[caseID]
	if box == nil {
		box = &executor{caseID: caseID, queue: make(chan job, m.capacity), stop: make(chan struct{})}
		m.boxes[caseID] = box
		m.wg.Add(1)
		go m.run(box)
	}
	m.mu.Unlock()
	j := job{ctx: ctx, fn: fn, done: make(chan jobResult, 1)}
	select {
	case box.queue <- j:
	case <-ctx.Done():
		return CommandResult{}, ctx.Err()
	default:
		return CommandResult{}, ErrMailboxOverloaded
	}
	select {
	case r := <-j.done:
		return r.result, r.err
	case <-ctx.Done():
		return CommandResult{}, ctx.Err()
	}
}

func (m *mailboxManager) run(box *executor) {
	defer m.wg.Done()
	timer := time.NewTimer(m.idle)
	defer timer.Stop()
	for {
		select {
		case j := <-box.queue:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			if err := j.ctx.Err(); err != nil {
				j.done <- jobResult{err: err}
			} else {
				r, err := j.fn()
				j.done <- jobResult{result: r, err: err}
			}
			timer.Reset(m.idle)
		case <-timer.C:
			m.mu.Lock()
			if len(box.queue) == 0 && m.boxes[box.caseID] == box {
				delete(m.boxes, box.caseID)
				m.mu.Unlock()
				return
			}
			m.mu.Unlock()
			timer.Reset(m.idle)
		case <-box.stop:
			return
		}
	}
}

func (m *mailboxManager) close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	for _, box := range m.boxes {
		close(box.stop)
	}
	m.boxes = map[string]*executor{}
	m.mu.Unlock()
	m.wg.Wait()
}
