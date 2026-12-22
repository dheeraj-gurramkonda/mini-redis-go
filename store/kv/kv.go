package kv

import (
	"fmt"
	"sort"

	"github.com/dheeraj-gurramkonda/simple-key-value-store/Store"
)

type Store struct {
	data    map[string]string
	maxSize int
}

func NewStore(maxSize int) *Store {
	return &Store{
		data:    make(map[string]string),
		maxSize: maxSize,
	}
}

func (s *Store) Len() int {
	return len(s.data)
}

func (s *Store) Keys() []string {
	keys := make([]string, 0, s.Len())
	for key := range s.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (s *Store) Get(key string) (string, error) {
	if key == "" {
		return "", store.ErrEmptyKey
	}
	val, ok := s.data[key]
	if !ok {
		return "", fmt.Errorf("key %s does not exists", key)
	} else {
		return val, nil
	}
}

func (s *Store) Set(key, value string) error {
	if key == "" {
		return store.ErrEmptyKey
	}
	if s.maxSize > 0 && s.Len() >= s.maxSize {
		return fmt.Errorf("Set(%q): %w", key, store.ErrStoreFull)
	}
	s.data[key] = value
	return nil
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

// Yet to Implement
func (s *Store) Incr(key string) (int, error) {
	if key == "" {
		return 0, store.ErrEmptyKey
	}
	return 0, nil
}
