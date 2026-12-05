# Phase 4 practice project

Run the concurrent task processor from this `src` folder:

```text
go run ./concurrent-task-processor
```

The program sends a fixed list of numbers to a small worker pool. Workers square the numbers, and the main goroutine collects the results.
