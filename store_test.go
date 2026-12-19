package main

import (
	"reflect"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore()
	store.Set("charlie", "3")
	store.Set("alpha", "1")
	store.Set("brave", "2")

	got := store.Keys()
	want := []string{"alpha", "brave", "charlie"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Keys got %v, wanted %v", got, want)
	}
}

func TestKeys_EmptyStore(t *testing.T) {
	store := NewStore()
	got := store.Keys()
	if len(got) != 0 {
		t.Errorf("Keys on empty store = %v, want empty slice", got)
	}
}