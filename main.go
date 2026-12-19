package main

import (
	"fmt"
)

func main() {
	s := NewStore()
	s.data["a"] = "vatsa"
	s.data["b"] = "harish"
	s.data["c"] = "nikil"

	val, _ := s.Get("b")
	fmt.Printf("%s \n", val)
	s.Delete("c")
	fmt.Println(s.data)
}
