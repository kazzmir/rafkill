package coroutine

import (
	"errors"
	"sync"
)

// Coroutine runs one section of work at a time, stopping at each yield until Run resumes it.
type Coroutine struct {
	resume, yielded chan struct{}
	cancel, done    chan struct{}
	stop            sync.Once
	run             sync.Mutex
	result          error // published by closing done
}

type YieldFunc func() error
type AcceptYieldFunc func(yield YieldFunc) error

var CoroutineFinished = errors.New("coroutine finished")
var CoroutineCancelled = errors.New("coroutine cancelled")

func MakeCoroutine(user AcceptYieldFunc) *Coroutine {
	c := &Coroutine{resume: make(chan struct{}), yielded: make(chan struct{}), cancel: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(c.done)
		select {
		case <-c.cancel:
			c.result = CoroutineCancelled
			return
		case <-c.resume:
		}
		c.result = user(func() error {
			select {
			case <-c.cancel:
				return CoroutineCancelled
			case c.yielded <- struct{}{}:
			}
			select {
			case <-c.cancel:
				return CoroutineCancelled
			case <-c.resume:
				return nil
			}
		})
		if c.result == nil {
			c.result = CoroutineFinished
		}
	}()
	return c
}

// Stop requests cancellation. A running callback must check the error from yield.
func (c *Coroutine) Stop() { c.stop.Do(func() { close(c.cancel) }) }

// Run resumes work and waits for the next yield or for the callback to return.
// A nil result means the coroutine yielded. Otherwise it has exited.
func (c *Coroutine) Run() error {
	c.run.Lock()
	defer c.run.Unlock()
	select {
	case <-c.done:
		return c.result
	case <-c.cancel:
		<-c.done
		return c.result
	case c.resume <- struct{}{}:
	}
	select {
	case <-c.yielded:
		return nil
	case <-c.done:
		return c.result
	}
}
