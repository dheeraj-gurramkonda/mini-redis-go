package main

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/dheeraj-gurramkonda/mini-redis-go/store"
)

type MetricsMiddleware struct {
	mu    sync.Mutex
	inner store.Storer

	getCalls, setCalls, incrCalls, deleteCalls, lenCalls, keysCalls int
	getMisses                                                       int
	totalGetLatency                                                 time.Duration
	totalSetLatency                                                 time.Duration
}

var _ store.Storer = (*MetricsMiddleware)(nil)

func NewMetricsMiddleware(inner store.Storer) *MetricsMiddleware {
	return &MetricsMiddleware{
		inner: inner,
	}
}

func (m *MetricsMiddleware) Get(key string) (string, error) {
	start := time.Now()
	val, err := m.inner.Get(key)
	elapsed := time.Since(start)
	m.mu.Lock()
	m.getCalls++
	if errors.Is(err, store.ErrKeyNotFound) {
		m.getMisses++
	}
	m.totalGetLatency += elapsed
	m.mu.Unlock()
	return val, err
}

func (m *MetricsMiddleware) Len() int {
	m.mu.Lock()
	m.lenCalls++
	m.mu.Unlock()
	return m.inner.Len()
}

func (m *MetricsMiddleware) Keys() []string {
	m.mu.Lock()
	m.keysCalls++
	m.mu.Unlock()
	return m.inner.Keys()
}

func (m *MetricsMiddleware) Set(key, value string) error {
	start := time.Now()
	err := m.inner.Set(key, value)
	elapsed := time.Since(start)
	m.mu.Lock()
	m.setCalls++
	m.totalSetLatency += elapsed
	m.mu.Unlock()
	return err
}

func (m *MetricsMiddleware) Delete(key string) {
	m.mu.Lock()
	m.deleteCalls++
	m.mu.Unlock()
	m.inner.Delete(key)

}

func (m *MetricsMiddleware) Incr(key string) (int, error) {
	m.mu.Lock()
	m.incrCalls++
	m.mu.Unlock()
	return m.inner.Incr(key)
}

func (m *MetricsMiddleware) Report() {
	m.mu.Lock()
	defer m.mu.Unlock()
	fmt.Println("=== Store Metrics ===")
	fmt.Printf("GET  calls: %d  (misses: %d)\n", m.getCalls, m.getMisses)
	fmt.Printf("SET  calls: %d  \n", m.setCalls)
	fmt.Printf("INCR  calls: %d  \n", m.incrCalls)
	fmt.Printf("DEL  calls: %d  \n", m.deleteCalls)
	fmt.Printf("LEN  calls: %d  \n", m.lenCalls)
	fmt.Printf("KEYS  calls: %d  \n", m.keysCalls)

	if m.getCalls > 0 {
		avg := m.totalGetLatency / time.Duration(m.getCalls)
		fmt.Printf("Avg GET latency : %v\n", avg)
	}
	if m.setCalls > 0 {
		avg := m.totalSetLatency / time.Duration(m.setCalls)
		fmt.Printf("Avg SET latency : %v\n", avg)
	}

}
