package ttl

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/dheeraj-gurramkonda/mini-redis-go/store"
)

type ttlEntry struct {
	value     string
	expiresAt time.Time
}

type TTLStore struct {
	mu   sync.RWMutex
	data map[string]ttlEntry
	ttl  time.Duration
}

var _ store.Storer = (*TTLStore)(nil)

func NewTTLStore(ttl time.Duration) *TTLStore {
	return &TTLStore{
		data: make(map[string]ttlEntry),
		ttl:  ttl,
	}
}

func (t *TTLStore) Set(key, value string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if key == "" {
		return store.ErrEmptyKey
	}
	t.data[key] = ttlEntry{
		value:     value,
		expiresAt: time.Now().Add(t.ttl),
	}
	return nil
}

func (t *TTLStore) Get(key string) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if key == "" {
		return "", store.ErrEmptyKey
	}
	entry, ok := t.data[key]
	if !ok {
		return "", fmt.Errorf("Get(%q): %w", key, store.ErrKeyNotFound)
	}
	if time.Now().After(entry.expiresAt) {
		delete(t.data, key)
		return "", fmt.Errorf("Get(%q): %w", key, store.ErrKeyNotFound)
	}
	return entry.value, nil
}

func (t *TTLStore) Delete(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.data, key)
}

func (t *TTLStore) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.data)
}

func (t *TTLStore) Keys() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	keys := make([]string, 0, len(t.data))
	for key := range t.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (t *TTLStore) Incr(key string) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if key == "" {
		return 0, store.ErrEmptyKey
	}
	entry, ok := t.data[key]
	if !ok || time.Now().After(entry.expiresAt) {
		t.data[key] = ttlEntry{value: "1", expiresAt: time.Now().Add(t.ttl)}
		return 1, nil
	}

	val, err := strconv.Atoi(entry.value)
	if err != nil {
		return 0, store.ErrNotInteger
	}
	val++
	entry.value = strconv.Itoa(val)
	t.data[key] = entry
	return val, nil
}
