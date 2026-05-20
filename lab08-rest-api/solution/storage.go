package main

import (
	"errors"
	"sort"
	"sync"
)

var ErrNotFound = errors.New("todo not found")

type Storage interface {
	Create(title string) (Todo, error)
	List() ([]Todo, error)
	Get(id int) (Todo, error)
	Update(t Todo) (Todo, error)
	Delete(id int) error
}

type MemStorage struct {
	mu     sync.RWMutex
	items  map[int]Todo
	nextID int
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		items:  map[int]Todo{},
		nextID: 0,
	}
}

func (m *MemStorage) Create(title string) (Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	t := Todo{ID: m.nextID, Title: title}
	m.items[t.ID] = t
	return t, nil
}

func (m *MemStorage) List() ([]Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Todo, 0, len(m.items))
	for _, t := range m.items {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (m *MemStorage) Get(id int) (Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.items[id]
	if !ok {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

func (m *MemStorage) Update(t Todo) (Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[t.ID]; !ok {
		return Todo{}, ErrNotFound
	}
	m.items[t.ID] = t
	return t, nil
}

func (m *MemStorage) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[id]; !ok {
		return ErrNotFound
	}
	delete(m.items, id)
	return nil
}
