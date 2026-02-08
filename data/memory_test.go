package data

import (
	"sync"
	"testing"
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
