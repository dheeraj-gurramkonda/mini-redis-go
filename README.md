# mini-redis-go

A small, thread-safe, in-memory **key-value store in Go**, modelled on a few Redis commands. It is a learning project built to practise Go concurrency, interfaces and testing, with every concurrency claim backed by tests that run under the race detector.

There is no networking: the store is a library, and `main.go` drives it directly with a set of demos.

## Features

- **Redis-style commands:** `Set`, `Get`, `Delete`, `Incr`, `Keys`, `Len`
- **Thread-safe `kv` store:** a `map` guarded by `sync.RWMutex`, so many readers run in parallel while writers get exclusive access
- **Atomic `Incr`:** a locked read-modify-write, so 1000 concurrent increments never lose an update
- **Optional size limit:** `NewStore(n)` rejects new keys past `n` with `ErrStoreFull` (`0` means unlimited), while overwriting existing keys is always allowed
- **TTL store:** keys expire after a set lifetime and are removed lazily on `Get`
- **Decorator middleware:** `LoggingMiddleware` and `MetricsMiddleware` wrap any `Storer` and can be stacked
- **Parallel command replay:** `RestoreOnBoot` runs commands in goroutines and collects errors over a channel

## Project layout

```
.
├── main.go                    # demo: ops, concurrent replay, service, TTL
├── command.go                 # Command type, dispatch, parallel RestoreOnBoot
├── service.go                 # SetKeyWithEncryption helper (base64)
├── middleware.go              # LoggingMiddleware
├── metrics_middleware.go      # MetricsMiddleware: counts and latency
├── middleware_test.go
├── metrics_middleware_test.go
└── store/
    ├── store.go               # Storer interface and shared errors
    ├── kv/                    # main engine: map + sync.RWMutex
    │   ├── kv.go
    │   ├── kv_test.go
    │   └── kv_rwmutex_test.go
    └── ttl/                   # keys that expire (lazy eviction)
        ├── ttl.go
        └── ttl_test.go
```

## The `Storer` interface

Everything is built around one interface, so engines and middleware are interchangeable:

```go
type Storer interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Incr(key string) (int, error)
	Keys() []string
	Delete(key string)
	Len() int
}
```

Shared errors: `ErrEmptyKey`, `ErrStoreFull`, `ErrNotInteger`. Errors are wrapped with `%w`, so callers can check them with `errors.Is`.

## Getting started

**Requirements:** Go 1.25 or newer (the code uses `sync.WaitGroup.Go`).

```sh
git clone https://github.com/dheeraj-gurramkonda/mini-redis-go.git
cd mini-redis-go

go run .                  # run the demos
go test ./...             # run all tests
go test -race ./...       # run all tests with the race detector
```

### Using the middleware

Every wrapper is itself a `Storer`, so they stack. A call travels logger, then metrics, then the real store, and the result comes back the same way:

```go
m := NewMetricsMiddleware(kv.NewStore(0))
s := NewLoggingMiddleware(m)

s.Set("pageviews", "0")
s.Incr("pageviews")
m.Report()
```

## What the demo shows

`go run .` runs four sections, each printing `[ok]` or `[FAIL]` for what it checks:

1. **Size limit:** a 4th key is rejected, `Incr` on a new key is rejected, `Incr` on an existing key still works
2. **Concurrent replay:** 1000 `INCR` commands in goroutines, plus two deliberately bad commands
3. **Service helper:** `SetKeyWithEncryption` stores and reads back a base64 value
4. **TTL store:** a key expires, stays counted until touched, then is evicted by `Get`

Excerpt from a real run:

```
========== 2. 1000 concurrent INCR commands (RestoreOnBoot) ==========
  errors reported by RestoreOnBoot (expect exactly 2):
Error: unknown op "WAT"
Error: key is mandatory
  [ok]   no increment was lost: expected 1000, got 1000
```

## Design notes

**Read-write lock.** Reads outnumber writes in a key-value store, so `kv.Store` uses `RWMutex`: `Get`, `Len` and `Keys` take the read lock; `Set`, `Delete` and `Incr` take the full lock. The lock is a named field (`mu`) rather than embedded, so `Lock` and `RLock` are not exposed on the store.

**`Incr` is a write.** It reads, adds one and writes back. Holding only a read lock there would let two goroutines read the same number and lose an increment, so it takes the full lock.

**Check before you insert.** `Set` and `Incr` decide whether a new key fits *before* touching the map, so a rejected call never changes the data.

**Lazy TTL eviction.** An expired key is detected and deleted when it is read. There is no background goroutine, which keeps the store simple. The trade-off is that expired keys stay in memory (and count in `Len`) until someone asks for them. `TTLStore.Get` can delete, so it takes the full lock, not the read lock.

**Middleware keeps its numbers honest.** `MetricsMiddleware` measures latency *before* taking its own lock and holds that lock only while updating counters, so measuring the store never slows the store down.

## Bugs found along the way

| Bug | How it showed up | Fix |
|---|---|---|
| Lost `Incr` updates | 1000 concurrent increments ended below 1000; `-race` reported a data race | Mutex around the read-modify-write |
| Deadlock in `Set` | Test hung forever when `maxSize > 0` | `Set` called `Len()` while holding the lock; use `len(s.data)` inside locked code |
| Deadlock in `Keys` | Same hang | Same cause, same fix |
| `Incr` bypassed the size limit | A full store could still grow through `Incr` | Check the limit in the "new key" branch only |
| Failed `Incr` deleted real data | A rejected call removed an existing key | Check first, never insert-then-undo |
| TTL `Get` deleted under `RLock` | `-race` only caught it once a test hit an *expired* key | Full `Lock` in `Get`, plus a test that exercises the delete path |
| Metrics counters raced | `-race` flagged `m.getCalls += 1` | Mutex around counter updates |
| Inflated latency numbers | Lock wait time was counted as store time | Measure `time.Since` before locking |

## Testing

```sh
go test -race -count=3 ./...
```

Highlights:
- **Concurrency tests:** 1000 goroutines on one counter; mixed readers and writers; concurrent `Clone`
- **Lock behaviour tests:** hold the lock in the test and assert readers don't block each other, writers do block readers, and `Set`, `Delete` and `Incr` wait for readers
- **Table-driven tests:** `Delete` cases for both stores
- **Middleware tests:** the logger is pointed at a `bytes.Buffer` and the log text is checked
- **Timing tests:** TTL expiry, eviction and refresh-on-`Set`

## Known limitations

- Data lives in memory only; there is no persistence
- No network server, so it can't be used with `redis-cli`
- `TTLStore` has no `Incr` yet, so it does not satisfy `Storer`
- Expired TTL keys are only removed when read
- `base64` in `SetKeyWithEncryption` is encoding, not encryption

## Ideas for next steps

- [ ] `TTLStore.Incr`, so it satisfies `Storer`
- [ ] A shared `ErrKeyNotFound` used by both stores
- [ ] A background cleaner goroutine for expired keys
- [ ] A TCP server speaking the Redis protocol (RESP)
- [ ] Persistence (append-only log)

## Acknowledgements

The overall design (the `Storer` interface, the `kv` and `ttl` stores, the middleware and the concurrent restore demo) follows the project from the *Advanced Go: Building your own Redis* course on [Codealong](https://codealong.dev/courses/advanced-go). The tests, fixes and write-ups here are my own.

## License

MIT
