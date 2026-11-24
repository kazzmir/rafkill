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
	coro := &Coroutine{resume: make(chan struct{}), yielded: make(chan struct{}), cancel: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(coro.done)
		select {
		case <-coro.cancel:
			coro.result = CoroutineCancelled
			return
		case <-coro.resume:
		}
		coro.result = user(func() error {
			select {
			case <-coro.cancel:
				return CoroutineCancelled
			case coro.yielded <- struct{}{}:
			}
			select {
			case <-coro.cancel:
				return CoroutineCancelled
			case <-coro.resume:
				return nil
			}
		})
		if coro.result == nil {
			coro.result = CoroutineFinished
		}
	}()
	return coro
}

// Stop requests cancellation. A running callback must check the error from yield.
func (coro *Coroutine) Stop() { coro.stop.Do(func() { close(coro.cancel) }) }

// Run resumes work and waits for the next yield or for the callback to return.
// A nil result means the coroutine yielded. Otherwise it has exited.
func (coro *Coroutine) Run() error {
	coro.run.Lock()
	defer coro.run.Unlock()
	select {
	case <-coro.done:
		return coro.result
	case <-coro.cancel:
		<-coro.done
		return coro.result
	case coro.resume <- struct{}{}:
	}
	select {
	case <-coro.yielded:
		return nil
	case <-coro.done:
		return coro.result
	}
}
