package data

import (
	"fmt"
	"sync"
)

type MemoryStorage struct {
	mutex sync.RWMutex
	data  map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string]string),
	}
}
func (memory *MemoryStorage) Set(key, value string) error {
	memory.mutex.Lock()
	defer memory.mutex.Unlock()
	memory.data[key] = value
	return nil
}
func (memory *MemoryStorage) Get(key string) (string, bool) {
	memory.mutex.RLock()
	defer memory.mutex.RUnlock()
	value, ok := memory.data[key]
	if !ok {
		fmt.Printf("Key %s not found\n", key)
		return "", ok
	}
	return value, ok
}
