package main

import (
	"log"
	"os"

	"github.com/dheeraj-gurramkonda/simple-key-value-store/store"
)

type LoggingMiddleware struct {
	inner  store.Storer
	logger *log.Logger
}

var _ store.Storer = (*LoggingMiddleware)(nil)

func NewLoggingMiddleware(inner store.Storer) *LoggingMiddleware {
	return &LoggingMiddleware{
		inner:  inner,
		logger: log.New(os.Stdout, "[Log] : ", log.Ltime|log.Lmicroseconds),
	}
}

func (l *LoggingMiddleware) Get(key string) (string, error) {
	val, err := l.inner.Get(key)

	if err != nil {
		l.logger.Printf("GET %q -> miss (%v)", key, err)
	} else {
		l.logger.Printf("GET %q -> hit", key)
	}

	return val, err
}

func (l *LoggingMiddleware) Len() int {
	return l.inner.Len()
}

func (l *LoggingMiddleware) Keys() []string {
	return l.inner.Keys()
}

func (l *LoggingMiddleware) Set(key, value string) error {
	err := l.inner.Set(key, value)
	if err != nil {
		l.logger.Printf("SET %q -> error (%v)", key, err)
	} else {
		l.logger.Printf("SET %q -> ok", key)
	}
	return err
}

func (l *LoggingMiddleware) Delete(key string) {
	l.logger.Printf("DELETE %q", key)
	l.inner.Delete(key)
}

func (l *LoggingMiddleware) Incr(key string) (int, error) {
	val, err := l.inner.Incr(key)
	if err != nil {
		l.logger.Printf("INCR %q -> error (%v)", key, err)
	} else {
		l.logger.Printf("INCR %q -> %d", key, val)
	}
	return val, err
}
