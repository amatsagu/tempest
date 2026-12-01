package tempest

import (
	"context"
	"sync"
	"time"

	"github.com/amatsagu/tempest/v2/discord"
)

const (
	workerWaitBudget  = 250 * time.Millisecond
	workerIdleTimeout = 10 * time.Second
)

type workerTask struct {
	reqCtx  context.Context
	session *httpSession
	cmd     *CommandInteraction
	cmp     *ComponentInteraction
	mdl     *ModalInteraction
	kind    discord.InteractionType
}

type workerSlot struct {
	ch       chan workerTask
	readyIdx int
}

type httpWorkerPool struct {
	notifyCh    chan struct{}
	stopCh      chan struct{}
	client      *Client
	ready       []*workerSlot
	mu          sync.Mutex
	workers     int
	inline      int
	maxWorkers  int
	idleTimeout time.Duration
	stopped     bool
}

func newHTTPWorkerPool(c *Client, maxWorkers int) *httpWorkerPool {
	return &httpWorkerPool{
		notifyCh:    make(chan struct{}, 1),
		stopCh:      make(chan struct{}),
		client:      c,
		maxWorkers:  maxWorkers,
		idleTimeout: workerIdleTimeout,
	}
}

func (p *httpWorkerPool) acquire(reqCtx context.Context) (*workerSlot, bool) {
	if p == nil || p.client == nil {
		return nil, false
	}
	if reqCtx != nil && reqCtx.Err() != nil {
		return nil, false
	}

	if slot, ok, done := p.tryAcquire(); done {
		return slot, ok
	}

	timer := p.client.acquireTimer(workerWaitBudget)
	defer p.client.releaseTimer(timer)

	for p.waitUntil(reqCtx, timer) {
		if slot, ok, done := p.tryAcquire(); done {
			return slot, ok
		}
	}

	return nil, false
}

func (p *httpWorkerPool) tryAcquire() (slot *workerSlot, ok bool, done bool) {
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return nil, false, true
	}

	if (p.workers-len(p.ready))+p.inline >= p.maxWorkers {
		p.mu.Unlock()
		return nil, false, false
	}

	if n := len(p.ready); n > 0 {
		slot = p.ready[n-1]
		p.ready[n-1] = nil
		p.ready = p.ready[:n-1]
		slot.readyIdx = -1
		p.mu.Unlock()
		return slot, true, true
	}

	p.workers++
	p.client.wg.Add(1)
	p.mu.Unlock()

	slot = &workerSlot{
		ch:       make(chan workerTask, 1),
		readyIdx: -1,
	}
	go p.workerLoop(slot)
	return slot, true, true
}

func (p *httpWorkerPool) acquireInline(reqCtx context.Context) bool {
	if p == nil || p.client == nil {
		return false
	}
	if reqCtx != nil && reqCtx.Err() != nil {
		return false
	}

	if ok, done := p.tryAcquireInline(); done {
		return ok
	}

	timer := p.client.acquireTimer(workerWaitBudget)
	defer p.client.releaseTimer(timer)

	for p.waitUntil(reqCtx, timer) {
		if ok, done := p.tryAcquireInline(); done {
			return ok
		}
	}

	return false
}

func (p *httpWorkerPool) tryAcquireInline() (ok bool, done bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stopped {
		return false, true
	}

	if (p.workers-len(p.ready))+p.inline >= p.maxWorkers {
		return false, false
	}

	p.inline++
	p.client.wg.Add(1)
	return true, true
}

func (p *httpWorkerPool) releaseInline() {
	if p == nil {
		return
	}

	p.mu.Lock()
	p.inline--
	shouldNotify := !p.stopped
	p.mu.Unlock()

	if shouldNotify {
		p.signal()
	}
	p.client.wg.Done()
}

func (p *httpWorkerPool) waitUntil(reqCtx context.Context, deadline *time.Timer) bool {
	var reqDone <-chan struct{}
	if reqCtx != nil {
		reqDone = reqCtx.Done()
	}

	select {
	case <-p.notifyCh:
		return true
	case <-deadline.C:
		return false
	case <-reqDone:
		return false
	case <-p.stopCh:
		return false
	}
}

func (p *httpWorkerPool) signal() {
	select {
	case p.notifyCh <- struct{}{}:
	default:
	}
}

func (p *httpWorkerPool) release(slot *workerSlot) bool {
	p.mu.Lock()
	if p.stopped {
		p.workers--
		p.mu.Unlock()
		return false
	}

	slot.readyIdx = len(p.ready)
	p.ready = append(p.ready, slot)
	p.mu.Unlock()

	p.signal()
	return true
}

func (p *httpWorkerPool) releaseUnused(slot *workerSlot) {
	if slot == nil {
		return
	}
	// Hand a no-op task so workerLoop safely returns to ready (re-arming its idle timer) or exits on stop.
	slot.ch <- workerTask{}
}

func (p *httpWorkerPool) removeIdle(slot *workerSlot) bool {
	p.mu.Lock()
	idx := slot.readyIdx
	if idx < 0 || idx >= len(p.ready) || p.ready[idx] != slot {
		p.mu.Unlock()
		return false
	}

	lastIdx := len(p.ready) - 1
	if idx != lastIdx {
		last := p.ready[lastIdx]
		p.ready[idx] = last
		last.readyIdx = idx
	}
	p.ready[lastIdx] = nil
	p.ready = p.ready[:lastIdx]
	slot.readyIdx = -1
	p.workers--
	p.mu.Unlock()

	p.signal()
	return true
}

func (p *httpWorkerPool) onWorkerStop() {
	p.mu.Lock()
	p.workers--
	p.mu.Unlock()
}

func (p *httpWorkerPool) stop() {
	if p == nil {
		return
	}

	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return
	}

	p.stopped = true
	for i, s := range p.ready {
		s.readyIdx = -1
		p.ready[i] = nil
	}
	p.ready = nil
	close(p.stopCh)
	p.mu.Unlock()
}

func (p *httpWorkerPool) workerLoop(slot *workerSlot) {
	defer p.client.wg.Done()

	idleTimer := p.client.acquireTimer(p.idleTimeout)
	defer p.client.releaseTimer(idleTimer)
	timerCh := idleTimer.C

	for {
		select {
		case task := <-slot.ch:
			p.client.runWorkerTask(task)
			if !p.release(slot) {
				return
			}
			if !idleTimer.Stop() {
				select {
				case <-idleTimer.C:
				default:
				}
			}
			idleTimer.Reset(p.idleTimeout)
			timerCh = idleTimer.C

		case <-timerCh:
			timerCh = nil
			if p.removeIdle(slot) {
				return
			}

		case <-p.stopCh:
			select {
			case task := <-slot.ch:
				p.client.runWorkerTask(task)
			default:
			}
			p.onWorkerStop()
			return
		}
	}
}

func (c *Client) runWorkerTask(task workerTask) {
	if task.kind == 0 {
		return
	}

	defer task.session.releaseRef()
	defer task.session.finishEmpty()

	ctx, cancel, stop := c.interactionContext(task.reqCtx, task.session)
	if cancel != nil {
		defer cancel()
	}
	if stop != nil {
		defer stop()
	}

	switch task.kind {
	case discord.ApplicationCommandInteractionType:
		_ = c.dispatchCommand(ctx, task.cmd)
	case discord.MessageComponentInteractionType:
		_ = c.dispatchComponent(ctx, task.cmp)
	case discord.ModalSubmitInteractionType:
		_ = c.dispatchModal(ctx, task.mdl)
	}
}
