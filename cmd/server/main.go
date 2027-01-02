package main

import (
	"log"

	"github.com/dheeraj-gurramkonda/mini-redis-go/server"
)

func main() {
	log.Fatal(server.ListenAndServe(":6380"))
}
