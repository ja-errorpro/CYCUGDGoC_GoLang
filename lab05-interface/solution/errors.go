package main

import "fmt"

type NotFoundError struct {
	Key string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("key %q not found", e.Key)
}

func Lookup(m map[string]string, key string) (string, error) {
	v, ok := m[key]
	if !ok {
		return "", fmt.Errorf("lookup failed: %w", &NotFoundError{Key: key})
	}
	return v, nil
}
