# Profiling FLAG programs

Part of **[The FLAG Book](flag-book.md)**.

`flag-lang profile` builds and runs a temporary instrumented binary with Go's
CPU, memory, blocking, mutex, and execution tracing support. The normal
`.flag-build/` inspect directory is not changed.

```bash
go run ./cmd/flag-lang profile path/to/main.flag
go run ./cmd/flag-lang profile -o profiles --all path/to/project.muse
go run ./cmd/flag-lang profile --cpu --trace --top 10 app.flag -- --workers 4
```

With no profile-kind flags, the command records CPU and heap profiles. `--all`
selects CPU, heap, allocations, block, mutex, and trace. Other explicit kind
flags select only those named:

- `--cpu` writes `cpu.pprof`
- `--mem` writes `heap.pprof` at process exit
- `--allocs` writes `allocs.pprof`
- `--block` writes `block.pprof`
- `--mutex` writes `mutex.pprof`
- `--trace` writes `trace.out`

By default, files go in `flag-profile/`, which is ignored by Git. `--top N`
prints `go tool pprof` summaries after the run (`N` defaults to 20; use `--top 0`
for no text summary). Open an interactive pprof view with:

```bash
go tool pprof -http=:8080 flag-profile/cpu.pprof
```

Inspect an execution trace with `go tool trace flag-profile/trace.out`.
Compiled FLAG functions appear under their generated Go names, such as `spin_`.

Without `--timeout`, the program runs until it exits. `--timeout 5s` limits a profile run. At timeout, `flag profile` sends SIGINT:
the profiled binary flushes its profiles and exits with status 130, and the
command treats the timeout as a successful collection. Long-running programs
can be given a larger timeout. If the process does not exit within about two
seconds, it is killed and incomplete profiles are possible.

For a long-running server, `--http addr` enables Go's standard `/debug/pprof`
endpoints on that address; use a suitable timeout:

```bash
go run ./cmd/flag-lang profile --http 127.0.0.1:6060 --timeout 1m server.flag
```

`--race` passes Go's race detector to the build of the profiled binary. It is
separate from Smoke's `flag-lang test -race`, which builds the test harness
with the race detector.
