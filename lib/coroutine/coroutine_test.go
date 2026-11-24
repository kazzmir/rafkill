package coroutine

import (
    "testing"
    "slices"
    "fmt"
    // "sync"
)

func TestCoroutine1(testing *testing.T) {
    var data []int

    work := func(yield YieldFunc) error {
        // fmt.Printf("work run 1\n")
        data = append(data, 1)
        // fmt.Printf("work yield 1\n")
        yield()
        // fmt.Printf("work run 2\n")
        data = append(data, 10, 11)
        return nil
    }

    coro := MakeCoroutine(work)

    // fmt.Printf("coroutine main run 1\n")
    coro.Run()
    // fmt.Printf("coroutine main run 2\n")
    if !slices.Equal(data, []int{1}) {
        testing.Error("data should be [1]")
    }
    data = append(data, 5)
    coro.Run()
    // fmt.Printf("coroutine main run 3\n")
    if !slices.Equal(data, []int{1, 5, 10, 11}) {
        testing.Error("data should be [1, 5, 10, 11]")
    }
}

func TestCoroutine2(testing *testing.T){
    count := 0
    work := func(yield YieldFunc) error {
        for count < 10 {
            count += 1
            yield()
        }

        return nil
    }

    coro := MakeCoroutine(work)
    for {
        err := coro.Run()
        if err != nil {
            break
        }
    }

    if count != 10 {
        testing.Error("count should be 10")
    }
}

func TestCoroutineError(test *testing.T) {
    myError := fmt.Errorf("my error")
    work := func(yield YieldFunc) error {
        yield()
        return myError
    }

    coro := MakeCoroutine(work)
    var err error
    for range 10 {
        err = coro.Run()
        if err != nil {
            break
        }
    }

    if err != myError {
        test.Error("error should have been myError")
    }
}

// Issue 1: Panic on repeated Run() after natural completion
// After coroutine finishes, Run() closes yieldFrom but doesn't set stopped=true.
// A subsequent Run() call will send on a closed channel, causing a panic.
func TestRunAfterNaturalCompletion(test *testing.T) {
    defer func() {
        if recovered := recover(); recovered != nil {
            test.Errorf("Run() panicked after coroutine finished: %v", recovered)
        }
    }()

    work := func(yield YieldFunc) error {
        return nil // finish immediately
    }

    coro := MakeCoroutine(work)

    // First Run() - coroutine finishes
    err := coro.Run()
    if err != CoroutineFinished {
        test.Errorf("expected CoroutineFinished, got %v", err)
    }

    // Second Run() - should not panic, should return an error
    err = coro.Run()
    if err == nil {
        test.Error("expected error on Run() after completion")
    }
}

// Issue 2: Panic on Stop() after natural completion
// If coroutine finishes naturally and Run() closes yieldFrom,
// calling Stop() will try to close an already-closed channel.
func TestStopAfterNaturalCompletion(test *testing.T) {
    defer func() {
        if recovered := recover(); recovered != nil {
            test.Errorf("Stop() panicked after coroutine finished: %v", recovered)
        }
    }()

    work := func(yield YieldFunc) error {
        return nil
    }

    coro := MakeCoroutine(work)

    // Run until completion
    err := coro.Run()
    if err != CoroutineFinished {
        test.Errorf("expected CoroutineFinished, got %v", err)
    }

    // Stop() after natural completion - should not panic
    coro.Stop()
}

// Issue 3: Yield return value should be checked for cancellation
// When Stop() is called, the yield function returns CoroutineCancelled.
// The user function should check this and exit gracefully.
func TestYieldReturnValueOnCancel(test *testing.T) {
    var yieldError error
    var iterations int

    work := func(yield YieldFunc) error {
        for range 100 {
            iterations++
            err := yield()
            if err != nil {
                yieldError = err
                return err // properly exit on cancellation
            }
        }
        return nil
    }

    coro := MakeCoroutine(work)

    // Run a few iterations
    coro.Run()
    coro.Run()
    coro.Run()

    // Stop mid-execution
    coro.Stop()

    // The yield should have returned CoroutineCancelled
    // Note: This requires one more Run() to propagate the cancellation
    coro.Run()

    if yieldError != CoroutineCancelled {
        test.Errorf("expected yield to return CoroutineCancelled, got %v", yieldError)
    }

    if iterations != 3 {
        test.Errorf("coroutine should have stopped early due to cancellation: %v", iterations)
    }
}

// Issue 4: Race condition on stopped flag
// Concurrent calls to Run() and Stop() can race on the stopped field.
/*
func TestConcurrentRunStop(test *testing.T) {
    defer func() {
        if recovered := recover(); recovered != nil {
            test.Errorf("concurrent Run/Stop caused panic: %v", recovered)
        }
    }()

    work := func(yield YieldFunc) error {
        for index := 0; index < 1000; index++ {
            if err := yield(); err != nil {
                return err
            }
        }
        return nil
    }

    coro := MakeCoroutine(work)

    var wg sync.WaitGroup
    wg.Add(2)

    // Goroutine 1: repeatedly call Run()
    go func() {
        defer wg.Done()
        for index := 0; index < 50; index++ {
            err := coro.Run()
            if err != nil {
                return
            }
        }
    }()

    // Goroutine 2: call Stop() after a short delay
    go func() {
        defer wg.Done()
        for index := 0; index < 10; index++ {
            coro.Run()
        }
        coro.Stop()
    }()

    wg.Wait()
}
*/

// Issue 5: Multiple concurrent Run() calls
// Calling Run() from multiple goroutines simultaneously causes races.
/*
func TestConcurrentRun(test *testing.T) {
    defer func() {
        if recovered := recover(); recovered != nil {
            test.Errorf("concurrent Run() caused panic: %v", recovered)
        }
    }()

    counter := 0
    work := func(yield YieldFunc) error {
        for index := 0; index < 100; index++ {
            counter++
            if err := yield(); err != nil {
                return err
            }
        }
        return nil
    }

    coro := MakeCoroutine(work)

    var wg sync.WaitGroup

    // Launch multiple goroutines all calling Run()
    for index := 0; index < 5; index++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for iteration := 0; iteration < 20; iteration++ {
                err := coro.Run()
                if err != nil {
                    return
                }
            }
        }()
    }

    wg.Wait()
}
*/

// Issue 6: Double Stop() call
// Calling Stop() twice should not panic.
func TestDoubleStop(test *testing.T) {
    defer func() {
        if recovered := recover(); recovered != nil {
            test.Errorf("double Stop() caused panic: %v", recovered)
        }
    }()

    work := func(yield YieldFunc) error {
        yield()
        return nil
    }

    coro := MakeCoroutine(work)
    coro.Run()

    // First Stop()
    coro.Stop()

    // Second Stop() - should not panic
    coro.Stop()
}
