# Phase 4 – Concurrency & Parallel Programming

**Goal:** Learn how Go runs work concurrently and coordinates goroutines safely.

Concurrency introduces new ways for bugs to happen. Start with small programs, use channels or synchronization deliberately, and run the race detector on code that shares data.

## Step 1 – Concurrency vs parallelism

Concurrency is structuring a program so multiple tasks can make progress during overlapping time. Parallelism is executing tasks at the same instant on multiple processors. A concurrent program may run on one processor; Go can also run goroutines in parallel when resources allow.

## Step 2 – Goroutines

A goroutine is a function executing concurrently. Start one with the `go` keyword:

```go
go doWork()
```

Goroutines are lightweight compared with operating-system threads, but they still need a clear way to finish and communicate.

## Step 3 – The main goroutine

The program starts by running `main` in a goroutine. When `main` returns, the process exits, even if other goroutines are still working. Wait for work to finish or receive its result before `main` ends.

## Step 4 – Anonymous goroutines

An anonymous function can be started as a goroutine:

```go
go func() {
    fmt.Println("work in another goroutine")
}()
```

The final `()` calls the function. Pass values as parameters when that makes it clear which values the goroutine uses.

## Step 5 – Channels

A channel carries values between goroutines. Create one with `make`:

```go
messages := make(chan string)
```

Channels can coordinate when one goroutine sends and another receives.

## Step 6 – Unbuffered channels

An unbuffered channel has no storage space. A send waits until a receiver is ready, and a receive waits until a sender is ready:

```go
messages := make(chan string)
go func() {
    messages <- "ready"
}()
message := <-messages
fmt.Println(message)
```

This hand-off provides synchronization as well as data transfer.

## Step 7 – Buffered channels

A buffered channel can hold a limited number of values before a receiver is needed:

```go
messages := make(chan string, 2)
messages <- "one"
messages <- "two"
fmt.Println(<-messages)
```

Sending blocks when the buffer is full; receiving blocks when it is empty. A buffer is not a substitute for deciding how goroutines finish.

## Step 8 – Sending and receiving data

Use `<-` to send to or receive from a channel:

```go
channel <- value // send
value := <-channel // receive
```

The channel's element type must match the value being sent. Decide which goroutine owns sending and receiving so the program's flow remains clear.

## Step 9 – Closing channels

Close a channel to signal that no more values will be sent:

```go
close(channel)
```

The sender should normally close the channel. Do not send on a closed channel; that causes a panic. Receiving from a closed channel returns remaining buffered values, then zero values with `ok == false`.

## Step 10 – Channel direction

Function parameters can restrict a channel to sending or receiving:

```go
func produce(output chan<- int) {
    output <- 1
}

func consume(input <-chan int) {
    fmt.Println(<-input)
}
```

`chan<- T` is send-only and `<-chan T` is receive-only. Direction makes a function's channel behavior clearer to callers.

## Step 11 – Range over channels

Use `range` to receive values until a channel is closed:

```go
for value := range channel {
    fmt.Println(value)
}
```

The loop ends after the channel is closed and all buffered values are read. If nobody closes the channel, the loop can wait forever.

## Step 12 – The `select` statement

`select` waits for one of several channel operations to become ready:

```go
select {
case value := <-results:
    fmt.Println(value)
case output <- next:
    fmt.Println("sent")
default:
    fmt.Println("no channel ready")
}
```

The `default` case runs immediately if no communication is ready. Without `default`, `select` waits until a case can proceed.

## Step 13 – WaitGroups

`sync.WaitGroup` waits for a group of goroutines to finish:

```go
var group sync.WaitGroup

group.Add(1)
go func() {
    defer group.Done()
    doWork()
}()

group.Wait()
```

Call `Add` before starting the goroutine. `Done` reduces the counter, and `Wait` blocks until it reaches zero. Do not copy a WaitGroup after it has started being used.

## Step 14 – Mutex

A mutex protects shared data so only one goroutine at a time accesses a critical section:

```go
var mu sync.Mutex
var total int

mu.Lock()
total++
mu.Unlock()
```

Use `defer mu.Unlock()` after locking when the critical section has multiple returns. Every lock must eventually be unlocked.

## Step 15 – RWMutex

`sync.RWMutex` supports multiple concurrent readers or one writer. Use `RLock`/`RUnlock` for read-only access and `Lock`/`Unlock` for changes. Choose it only when a workload has enough concurrent reads to justify the extra complexity; a regular mutex is simpler.

## Step 16 – Race conditions

A data race occurs when goroutines access the same memory at the same time, at least one access writes, and there is no synchronization. Protect shared data with a mutex or design communication around channels.

Use Go's race detector while testing:

```text
go test -race ./...
```

The race detector finds many races during runs, but a clean run does not prove that every possible execution is race-free.

## Step 17 – Deadlocks

A deadlock occurs when goroutines wait forever for work or resources that cannot become available. Common examples include waiting on an unbuffered channel with no receiver, or locking a mutex and never unlocking it.

Make ownership and completion signals explicit. Go often reports a deadlock when all goroutines are blocked and no progress is possible.

## Step 18 – The `context` package

`context.Context` carries cancellation signals and deadlines through a call chain. It is commonly passed as the first function parameter:

```go
func doWork(ctx context.Context) error {
    // Check ctx.Done() while doing work.
    return nil
}
```

Contexts are useful for stopping work that is no longer needed. They are not general-purpose containers for optional function parameters.

## Step 19 – Context cancellation

Create a cancellable context with `context.WithCancel`. Call its cancel function to close `Done()`:

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

select {
case <-ctx.Done():
    fmt.Println("work cancelled")
case result := <-results:
    fmt.Println(result)
}
```

Long-running goroutines should periodically check the context and return when cancelled. Always call the cancel function to release associated resources.

## Step 20 – Worker pools

A worker pool starts a fixed number of goroutines that read jobs from a channel and send results to another channel. This limits how much work runs at the same time:

```go
func worker(jobs <-chan int, results chan<- int) {
    for job := range jobs {
        results <- job * 2
    }
}
```

The coordinating code starts workers, sends jobs, closes the jobs channel, and waits for workers before closing results. Define who closes each channel; only the sender should close it.

## Step 21 – Fan-in and fan-out patterns

Fan-out sends work to multiple workers. Fan-in combines results from multiple producers into one channel. A worker pool is a simple fan-out pattern; a coordinator can gather results into a single output stream for fan-in.

Keep the first version small: use a known number of jobs and make sure every goroutine has a clear exit path.

## Step 22 – Synchronization

Synchronization means coordinating goroutines so operations happen safely and in the required order. Go provides channels, `sync.WaitGroup`, `sync.Mutex`, `sync.RWMutex`, and contexts for different needs:

- Use channels to pass values or signal events.
- Use a WaitGroup to wait for a group of goroutines.
- Use a mutex to protect shared mutable data.
- Use a context to request cancellation.

Do not add synchronization without a reason. First understand which goroutines own the data and how their work ends.

## Practice project – Concurrent task processor

Build a terminal program that processes a fixed list of simple in-memory tasks:

1. Create a list of integer jobs.
2. Start a small fixed number of workers.
3. Send jobs over a channel and collect results.
4. Use a WaitGroup or a clear channel-closing pattern to wait for completion.
5. Add a cancellation option after the basic version works.
6. Run `go test -race ./...` after adding tests.

**Keep it simple:** no network requests, APIs, databases, or file handling are needed. Focus on goroutine lifetime, channel ownership, and synchronization.
