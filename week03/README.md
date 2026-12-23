# Week 3 — Concurrency in Go (`batchapp`)

## Structure
- `go.mod` — module `batchapp`
- `batch/batch.go` — `Book`, `Generate`, `CountSequential`, `CountChannels`, `CountMutex`
- `main.go` — CLI modes (`all`, `racy`, `cancel`) and `countRacy`
- `exercises.go` — solutions for Practical exercises (Basic B1–B4, Intermediate I1–I4, Advanced A1–A4)

## Commands
```bash
go run .
go run -race .
go run -race -mode=racy .
go run -mode=cancel .

Saved Outputs (Self-study)

1. Compare counts (go run . / go run -race .)
Plaintext
sequential: 325
channels:   325 <nil>
mutex:      325
all equal:  true

2. Race detector (go run -race -mode=racy .)
Plaintext
WARNING: DATA RACE
Write at ... by goroutine ...:
  main.countRacy.func1()
      .../week03/main.go:...
Previous write at ... by goroutine ...:
  main.countRacy.func1()
      .../week03/main.go:...
racy: <number <= 325>

3. Cancellation (go run -mode=cancel .)
Plaintext
counted before stop: true
error: context canceled
all workers exited: true

Notes
Producer closes jobs with defer close(jobs) because it is the only sender into jobs. Workers must not close results because multiple workers send into it; instead, a coordinator waits on wg.Wait() and then calls close(results) so main's range results can finish without deadlock or panic. In CountMutex, mu.Lock() and mu.Unlock() protect only total++ (the shared counter write), while each goroutine reads its own slice slice-part without races. Workers and the producer stop early when <-ctx.Done() becomes ready in select, and workers also exit naturally when range jobs ends after jobs is closed.