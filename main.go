package main

import (
	"fmt"

	"github.com/dheeraj-gurramkonda/simple-key-value-store/store/kv"
)

func main() {
	s := NewLoggingMiddleware(kv.NewStore(0))

	s.Set("pageviews", "0")

	const hits = 1000
	cmds := make([]Command, hits)
	for i := range cmds {
		cmds[i] = Command{Op: "INCR", Key: "pageviews"}
	}

	cmds = append(cmds,
		Command{Op: "INCR", Key: ""},
		Command{Op: "WAT", Key: "pageviews"},
	)

	RestoreOnBoot(s, cmds)

	got, _ := s.Get("pageviews")
	fmt.Printf("expected: %d\n", hits)
	fmt.Printf("got:      %s\n", got)

	out, err := SetKeyWithEncryption(s, "greeting", "hello")
	fmt.Println(out, err)
}
