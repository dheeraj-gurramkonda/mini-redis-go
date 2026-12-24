package main

import (
	"encoding/base64"

	"github.com/dheeraj-gurramkonda/simple-key-value-store/store"
)

func SetKeyWithEncryption(s store.Storer, key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	err := s.Set(key, encoded)
	if err != nil {
		return "", err
	}
	return s.Get(key)
}
