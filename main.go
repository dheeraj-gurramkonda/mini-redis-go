package main

import (
	"fmt"
)

type Store struct {
	data map[string]string
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func (s *Store) Get(key string) (string, bool) {
	val, ok := s.data[key]
	return val, ok
}

func (s *Store) Set(key, value string) {
	s.data[key] = value
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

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
