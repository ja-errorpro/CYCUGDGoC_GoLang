package main

// TODO: define NotFoundError{Key string} and make it implement error.
//
// TODO: Lookup(m map[string]string, key string) (string, error)
//   - on hit: return value, nil
//   - on miss: return "", fmt.Errorf("lookup failed: %w", &NotFoundError{Key: key})
