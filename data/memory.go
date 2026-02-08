package data

import (
	"fmt"
	"sync"
	"time"
)

type MemoryStorage struct {
	mutex  sync.RWMutex
	data   map[string]string
	expiry map[string]time.Time
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data:   make(map[string]string),
		expiry: make(map[string]time.Time),
	}
}

// Set stores a key-value pair in memory
// It does not handle expiration here; that is managed separately
func (memory *MemoryStorage) Set(key, value string) error {
	memory.mutex.Lock()
	defer memory.mutex.Unlock()
	memory.data[key] = value
	return nil
}

// Get retrieves the value for a key, checking for expiration
// If the key has expired, it deletes it and returns not found
func (memory *MemoryStorage) Get(key string) (string, bool) {
	memory.mutex.Lock()
	defer memory.mutex.Unlock()

	value, ok := memory.data[key]
	if !ok {
		fmt.Printf("Key %s not found\n", key)
		return "", ok
	}

	if expiryTime, hasExpiry := memory.expiry[key]; hasExpiry {
		if time.Now().After(expiryTime) {
			delete(memory.data, key)
			delete(memory.expiry, key)
			fmt.Printf("Key %s has expired, deleting\n", key)
			return "", false
		}
	}

	return value, ok
}

// SetExpiry sets the expiration time for a key
func (memory *MemoryStorage) SetExpiry(key string, expiry time.Time) {
	memory.mutex.Lock()
	defer memory.mutex.Unlock()
	memory.expiry[key] = expiry
}

// GetExpiry returns the expiration time for a key and whether it has an expiry set
func (memory *MemoryStorage) GetExpiry(key string) (time.Time, bool) {
	memory.mutex.RLock()
	defer memory.mutex.RUnlock()
	expiry, ok := memory.expiry[key]
	return expiry, ok
}

// IsExpired checks if a key has expired (doesn't delete it)
func (memory *MemoryStorage) IsExpired(key string) bool {
	memory.mutex.RLock()
	defer memory.mutex.RUnlock()
	if expiryTime, hasExpiry := memory.expiry[key]; hasExpiry {
		return time.Now().After(expiryTime)
	}
	return false
}

// Delete removes a key and its expiry from storage
func (memory *MemoryStorage) Delete(key string) {
	memory.mutex.Lock()
	defer memory.mutex.Unlock()
	delete(memory.data, key)
	delete(memory.expiry, key)
}

// Exists checks if a key exists and is not expired
// If the key has expired, it deletes it and returns false
func (memory *MemoryStorage) Exists(key string) bool {
	memory.mutex.Lock()
	defer memory.mutex.Unlock()

	_, ok := memory.data[key]
	if !ok {
		return false
	}

	if expiryTime, hasExpiry := memory.expiry[key]; hasExpiry {
		if time.Now().After(expiryTime) {
			delete(memory.data, key)
			delete(memory.expiry, key)
			return false
		}
	}

	return true
}
