package data

import "sync"

type MemoryStorage struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewMemoryStorage() *MemoryStorage
func (m *MemoryStorage) Set(key, value string) error
func (m *MemoryStorage) Get(key string) (string, bool)
