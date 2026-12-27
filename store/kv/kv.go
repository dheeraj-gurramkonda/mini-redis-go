package kv

import (
	"fmt"
	"maps"
	"sort"
	"strconv"
	"sync"

	"github.com/dheeraj-gurramkonda/mini-redis-go/store"
)

type Store struct {
	mu      sync.RWMutex
	data    map[string]string
	maxSize int
}

var _ store.Storer = (*Store)(nil)

func NewStore(maxSize int) *Store {
	return &Store{
		data:    make(map[string]string),
		maxSize: maxSize,
	}
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for key := range s.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (s *Store) Get(key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if key == "" {
		return "", store.ErrEmptyKey
	}
	val, ok := s.data[key]
	if !ok {
		return "", fmt.Errorf("Get(%q): %w", key, store.ErrKeyNotFound)
	} else {
		return val, nil
	}
}

func (s *Store) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key == "" {
		return store.ErrEmptyKey
	}
	s.data[key] = value
	if s.maxSize > 0 && len(s.data) > s.maxSize {
		delete(s.data, key)
		return fmt.Errorf("Set(%q): %w", key, store.ErrStoreFull)
	}
	return nil
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}

func (s *Store) Incr(key string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key == "" {
		return 0, store.ErrEmptyKey
	}

	if _, exists := s.data[key]; !exists {
		if s.maxSize > 0 && len(s.data) >= s.maxSize {
			return 0, fmt.Errorf("Incr(%q): %w", key, store.ErrStoreFull)
		}
		s.data[key] = "1"
		return 1, nil
	}

	val, err := strconv.Atoi(s.data[key])
	if err != nil {
		return 0, store.ErrNotInteger
	}
	val++
	s.data[key] = strconv.Itoa(val)
	return val, nil
}

func (s *Store) Clone() *Store {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return &Store{
		data:    maps.Clone(s.data),
		maxSize: s.maxSize,
	}
}
