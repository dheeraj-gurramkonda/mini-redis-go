package main

import (
	"fmt"

	"github.com/dheeraj-gurramkonda/simple-key-value-store/store"
)

type Command struct {
	Op string 
	Key string
	Value string
}

func dispatch(s store.Storer, c Command) error {
	switch c.Op {
	case "SET" :
		return s.Set(c.Key, c.Value)
	case "INCR" :
		_ , err := s.Incr(c.Key)
		return err
	default :
		return fmt.Errorf("unknown op %q", c.Op)
	}
}