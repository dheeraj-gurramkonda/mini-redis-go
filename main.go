package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/dheeraj-gurramkonda/mini-redis-go/store"
	"github.com/dheeraj-gurramkonda/mini-redis-go/store/kv"
	"github.com/dheeraj-gurramkonda/mini-redis-go/store/ttl"
)

func main() {
	demoBasicOps()
	demoConcurrentRestore()
	demoService()
	demoTTL()
	demoTTLAsStorer()
}

// section prints a heading so the output is easy to scan.
func section(title string) {
	fmt.Printf("\n========== %s ==========\n", title)
}

// check prints [ok] or [FAIL] so you can see at a glance whether a result
// matches what you expect.
func check(name string, ok bool) {
	if ok {
		fmt.Printf("  [ok]   %s\n", name)
	} else {
		fmt.Printf("  [FAIL] %s\n", name)
	}
}

// ---------------------------------------------------------------------------
//  1. Basic operations, a store size limit, and the decorator stack.
//     Every call below goes: logger -> metrics -> real store.
//
// ---------------------------------------------------------------------------
func demoBasicOps() {
	section("1. Basic ops with a size limit (logging + metrics)")

	m := NewMetricsMiddleware(kv.NewStore(3)) // room for 3 keys only
	s := NewLoggingMiddleware(m)

	s.Set("a", "1")
	s.Set("b", "2")
	s.Set("c", "3")

	// A 4th NEW key must be rejected...
	err := s.Set("d", "4")
	check("Set of a 4th key is rejected with ErrStoreFull", errors.Is(err, store.ErrStoreFull))

	// ...and so must Incr on a new key.
	_, err = s.Incr("zzz")
	check("Incr of a new key on a full store is rejected", errors.Is(err, store.ErrStoreFull))

	// But changing an EXISTING key is always allowed.
	n, err := s.Incr("a")
	check("Incr of an existing key still works on a full store (a: 1 -> 2)", err == nil && n == 2)

	_, err = s.Get("nope")
	check("Get of a missing key returns ErrKeyNotFound", errors.Is(err, store.ErrKeyNotFound))

	_, err = s.Get("")
	check("Get with an empty key returns ErrEmptyKey", errors.Is(err, store.ErrEmptyKey))

	fmt.Println("  keys:", s.Keys(), " len:", s.Len())

	s.Delete("b")
	check("Delete removes a key (len is now 2)", s.Len() == 2)

	m.Report()
}

// ---------------------------------------------------------------------------
//  2. 1000 concurrent INCRs through goroutines and a channel.
//     No logger here: 1000 log lines would bury the results.
//
// ---------------------------------------------------------------------------
func demoConcurrentRestore() {
	section("2. 1000 concurrent INCR commands (RestoreOnBoot)")

	m := NewMetricsMiddleware(kv.NewStore(0)) // 0 = unlimited
	m.Set("pageviews", "0")

	const hits = 1000
	cmds := make([]Command, hits)
	for i := range cmds {
		cmds[i] = Command{Op: "INCR", Key: "pageviews"}
	}

	// Two deliberately bad commands to exercise the error channel.
	cmds = append(cmds,
		Command{Op: "INCR", Key: ""},         // empty key  -> ErrEmptyKey
		Command{Op: "WAT", Key: "pageviews"}, // unknown op -> rejected by dispatch
	)

	fmt.Println("  errors reported by RestoreOnBoot (expect exactly 2):")
	RestoreOnBoot(m, cmds)

	got, _ := m.Get("pageviews")
	check(fmt.Sprintf("no increment was lost: expected %d, got %s", hits, got), got == fmt.Sprint(hits))

	m.Report()
	fmt.Println("  note: INCR calls should be 1001 (WAT never reaches Incr)")
}

// ---------------------------------------------------------------------------
// 3. The service helper (base64 is encoding, not real encryption).
// ---------------------------------------------------------------------------
func demoService() {
	section("3. SetKeyWithEncryption")

	s := kv.NewStore(0)

	out, err := SetKeyWithEncryption(s, "greeting", "hello")
	check("returns the encoded value without error", err == nil && out == "aGVsbG8=")
	fmt.Println("  stored value:", out)

	decoded, err := base64.StdEncoding.DecodeString(out)
	check("decoding it gives back the original text", err == nil && string(decoded) == "hello")

	_, err = SetKeyWithEncryption(s, "", "x")
	check("an empty key is rejected", errors.Is(err, store.ErrEmptyKey))
}

// ---------------------------------------------------------------------------
// 4. The TTL store on its own: keys expire, and are removed lazily on Get.
// ---------------------------------------------------------------------------
func demoTTL() {
	section("4. TTL store (200ms lifetime)")

	t := ttl.NewTTLStore(200 * time.Millisecond)
	t.Set("session", "abc123")

	v, err := t.Get("session")
	check("a fresh key can be read", err == nil && v == "abc123")

	fmt.Println("  sleeping 300ms so the key expires...")
	time.Sleep(300 * time.Millisecond)

	check("expired key is still counted until someone asks for it (lazy eviction)", t.Len() == 1)

	_, err = t.Get("session")
	check("Get on an expired key returns ErrKeyNotFound", errors.Is(err, store.ErrKeyNotFound))
	fmt.Println("  error text:", err)

	check("that Get removed the key (len is now 0)", t.Len() == 0)
}

// ---------------------------------------------------------------------------
//  5. TTLStore now has Incr, so it is a real Storer. The same RestoreOnBoot and
//     middleware that worked with kv.Store work with it, with no other changes.
//
// ---------------------------------------------------------------------------
func demoTTLAsStorer() {
	section("5. TTLStore used as a Storer (RestoreOnBoot + metrics)")

	// Compile-time proof, shown in the demo: this line only builds if
	// *TTLStore has every method of the Storer interface.
	var s store.Storer = ttl.NewTTLStore(time.Minute)
	m := NewMetricsMiddleware(s)

	const hits = 500
	cmds := make([]Command, 0, hits+1)
	for i := 0; i < hits; i++ {
		cmds = append(cmds, Command{Op: "INCR", Key: "visits"})
	}
	cmds = append(cmds, Command{Op: "SET", Key: "greeting", Value: "hi"})

	RestoreOnBoot(m, cmds)

	got, _ := m.Get("visits")
	check(fmt.Sprintf("500 concurrent INCRs on a TTLStore lost nothing (got %s)", got), got == fmt.Sprint(hits))

	hi, err := m.Get("greeting")
	check("SET through the same path works", err == nil && hi == "hi")

	m.Report()

	// An expired counter restarts at 1, like Redis. Incr does not extend life.
	fmt.Println("  --- expiry through the wrapper (150ms lifetime) ---")
	short := NewMetricsMiddleware(ttl.NewTTLStore(150 * time.Millisecond))

	short.Incr("n")
	two, _ := short.Incr("n")
	check("counter reaches 2 before it expires", two == 2)

	time.Sleep(250 * time.Millisecond)

	again, err := short.Incr("n")
	check("after expiry the counter restarts at 1 with no error", err == nil && again == 1)
}
