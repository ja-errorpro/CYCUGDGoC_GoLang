package main

import (
	"crypto/rand"
	"errors"
	"sync"
)

const (
	codeLen   = 6
	alphabet  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	maxRetry  = 5
)

var ErrNotFound = errors.New("link not found")

type Link struct {
	Code string `json:"code"`
	URL  string `json:"url"`
}

type Store interface {
	Save(url string) (string, error)
	Get(code string) (string, error)
	All() []Link
}

type MemStore struct {
	mu    sync.RWMutex
	links map[string]string
}

func NewMemStore() *MemStore {
	return &MemStore{links: map[string]string{}}
}

func (m *MemStore) Save(url string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := 0; i < maxRetry; i++ {
		code, err := randomCode(codeLen)
		if err != nil {
			return "", err
		}
		if _, exists := m.links[code]; exists {
			continue
		}
		m.links[code] = url
		return code, nil
	}
	return "", errors.New("could not generate unique code after retries")
}

func (m *MemStore) Get(code string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	url, ok := m.links[code]
	if !ok {
		return "", ErrNotFound
	}
	return url, nil
}

func (m *MemStore) All() []Link {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Link, 0, len(m.links))
	for code, url := range m.links {
		out = append(out, Link{Code: code, URL: url})
	}
	return out
}

func randomCode(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i := range buf {
		buf[i] = alphabet[int(buf[i])%len(alphabet)]
	}
	return string(buf), nil
}
