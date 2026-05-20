package main

import "errors"

var ErrNotFound = errors.New("todo not found")

// Storage abstracts the persistence layer. Any implementation must be
// safe for concurrent use.
type Storage interface {
	Create(title string) (Todo, error)
	List() ([]Todo, error)
	Get(id int) (Todo, error)
	Update(t Todo) (Todo, error)
	Delete(id int) error
}

// MemStorage is an in-memory Storage protected by sync.RWMutex.
type MemStorage struct {
	// TODO: fields — map[int]Todo, nextID int, sync.RWMutex
}

func NewMemStorage() *MemStorage {
	// TODO
	return &MemStorage{}
}

// TODO: implement Create / List / Get / Update / Delete on *MemStorage.
//   - Create assigns a new ID, starting from 1.
//   - Get / Update / Delete return ErrNotFound if the id is missing.
//   - List returns todos sorted by ID ascending.
