package data

import (
	"sync"
	"testing"
	"time"
)

func TestNewMemoryStorage(t *testing.T) {
	storage := NewMemoryStorage()
	if storage == nil {
		t.Fatal("NewMemoryStorage() returned nil")
	}
	if storage.data == nil {
		t.Error("storage.data is nil, expected initialized map")
	}
}

func TestMemoryStorage_SetAndGet(t *testing.T) {
	storage := NewMemoryStorage()

	// Test setting and getting a value
	err := storage.Set("foo", "bar")
	if err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	value, ok := storage.Get("foo")
	if !ok {
		t.Fatal("Get() returned ok=false, expected true")
	}
	if value != "bar" {
		t.Errorf("Get() = %v, want %v", value, "bar")
	}
}

func TestMemoryStorage_Get_NotFound(t *testing.T) {
	storage := NewMemoryStorage()

	value, ok := storage.Get("nonexistent")
	if ok {
		t.Fatal("Get() returned ok=true for non-existent key")
	}
	if value != "" {
		t.Errorf("Get() = %v, want empty string", value)
	}
}

func TestMemoryStorage_Set_Overwrite(t *testing.T) {
	storage := NewMemoryStorage()

	storage.Set("key", "value1")
	storage.Set("key", "value2")

	value, ok := storage.Get("key")
	if !ok {
		t.Fatal("Get() returned ok=false")
	}
	if value != "value2" {
		t.Errorf("Get() = %v, want %v", value, "value2")
	}
}

func TestMemoryStorage_MultipleKeys(t *testing.T) {
	storage := NewMemoryStorage()

	pairs := map[string]string{
		"foo":  "bar",
		"hello": "world",
		"num":   "42",
	}

	for k, v := range pairs {
		storage.Set(k, v)
	}

	for k, expectedV := range pairs {
		value, ok := storage.Get(k)
		if !ok {
			t.Errorf("Get(%q) returned ok=false", k)
			continue
		}
		if value != expectedV {
			t.Errorf("Get(%q) = %v, want %v", k, value, expectedV)
		}
	}
}

func TestMemoryStorage_ConcurrentAccess(t *testing.T) {
	storage := NewMemoryStorage()
	var wg sync.WaitGroup

	// Launch multiple goroutines writing to different keys
	numGoroutines := 100
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := "key" + string(rune('0'+n%10))
			value := "value" + string(rune('0'+n%10))
			storage.Set(key, value)
		}(i)
	}

	wg.Wait()

	// Verify we can still read without deadlock
	value, ok := storage.Get("key0")
	if !ok {
		t.Error("Concurrent writes may have caused data loss")
	}
	if value == "" {
		t.Error("Expected a value, got empty string")
	}
}

func TestMemoryStorage_EmptyString(t *testing.T) {
	storage := NewMemoryStorage()

	// Test storing and retrieving an empty string
	err := storage.Set("empty", "")
	if err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	value, ok := storage.Get("empty")
	if !ok {
		t.Fatal("Get() returned ok=false for key with empty string value")
	}
	if value != "" {
		t.Errorf("Get() = %v, want empty string", value)
	}
}

func TestMemoryStorage_SetExpiry(t *testing.T) {
	storage := NewMemoryStorage()

	// Set a value with expiry
	storage.Set("foo", "bar")
	expiry := time.Now().Add(100 * time.Millisecond)
	storage.SetExpiry("foo", expiry)

	// Verify expiry was set
	retrievedExpiry, ok := storage.GetExpiry("foo")
	if !ok {
		t.Fatal("GetExpiry() returned ok=false for key with expiry")
	}
	// Check if expiry times are approximately equal (within 1 second for test timing)
	diff := retrievedExpiry.Sub(expiry)
	if diff < 0 {
		diff = -diff
	}
	if diff > time.Second {
		t.Errorf("GetExpiry() = %v, want approximately %v", retrievedExpiry, expiry)
	}
}

func TestMemoryStorage_GetExpiry_NotFound(t *testing.T) {
	storage := NewMemoryStorage()

	// Try to get expiry for non-existent key
	_, ok := storage.GetExpiry("nonexistent")
	if ok {
		t.Fatal("GetExpiry() returned ok=true for non-existent key")
	}
}

func TestMemoryStorage_IsExpired(t *testing.T) {
	storage := NewMemoryStorage()

	// Set a key with past expiry
	storage.Set("expired", "value")
	pastExpiry := time.Now().Add(-1 * time.Hour)
	storage.SetExpiry("expired", pastExpiry)

	if !storage.IsExpired("expired") {
		t.Error("IsExpired() returned false for key with past expiry")
	}

	// Set a key with future expiry
	storage.Set("notexpired", "value")
	futureExpiry := time.Now().Add(1 * time.Hour)
	storage.SetExpiry("notexpired", futureExpiry)

	if storage.IsExpired("notexpired") {
		t.Error("IsExpired() returned true for key with future expiry")
	}
}

func TestMemoryStorage_Get_ExpiredKey(t *testing.T) {
	storage := NewMemoryStorage()

	// Set a key with short expiry
	storage.Set("foo", "bar")
	expiry := time.Now().Add(50 * time.Millisecond)
	storage.SetExpiry("foo", expiry)

	// Key should exist immediately
	value, ok := storage.Get("foo")
	if !ok {
		t.Fatal("Get() returned ok=false immediately after set")
	}
	if value != "bar" {
		t.Errorf("Get() = %v, want 'bar'", value)
	}

	// Wait for expiry
	time.Sleep(100 * time.Millisecond)

	// Key should be deleted after expiry
	value, ok = storage.Get("foo")
	if ok {
		t.Errorf("Get() returned ok=true after expiry, value = %v", value)
	}
}

func TestMemoryStorage_Delete(t *testing.T) {
	storage := NewMemoryStorage()

	// Set a key with expiry
	storage.Set("foo", "bar")
	expiry := time.Now().Add(1 * time.Hour)
	storage.SetExpiry("foo", expiry)

	// Delete the key
	storage.Delete("foo")

	// Verify both value and expiry are gone
	_, ok := storage.Get("foo")
	if ok {
		t.Error("Get() returned ok=true after Delete")
	}

	_, ok = storage.GetExpiry("foo")
	if ok {
		t.Error("GetExpiry() returned ok=true after Delete")
	}
}

func TestMemoryStorage_Exists(t *testing.T) {
	storage := NewMemoryStorage()

	// Non-existent key
	if storage.Exists("nonexistent") {
		t.Error("Exists() returned true for non-existent key")
	}

	// Existing key
	storage.Set("foo", "bar")
	if !storage.Exists("foo") {
		t.Error("Exists() returned false for existing key")
	}

	// Expired key
	storage.Set("expired", "value")
	expiry := time.Now().Add(-1 * time.Hour)
	storage.SetExpiry("expired", expiry)
	if storage.Exists("expired") {
		t.Error("Exists() returned true for expired key")
	}
}
