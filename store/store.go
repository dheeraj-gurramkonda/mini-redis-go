package store

import (
	"errors"
)

type Storer interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Incr(key string) (int, error)
	Keys() []string
	Delete(key string)
	Len() int
}

var (
	ErrEmptyKey    = errors.New("key is mandatory")
	ErrStoreFull   = errors.New("store is full")
	ErrNotInteger  = errors.New("value is not an integer")
	ErrKeyNotFound = errors.New("key not found")
)
