package cmd

import (
	"redis-go/data"
	"testing"
	"time"
)

func TestSetCommand_Execute_Success(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "SET foo bar",
			args: []string{"SET", "foo", "bar"},
			want: "+OK\r\n",
		},
		{
			name: "SET with longer value",
			args: []string{"SET", "greeting", "hello world"},
			want: "+OK\r\n",
		},
		{
			name: "SET with numeric value",
			args: []string{"SET", "count", "42"},
			want: "+OK\r\n",
		},
		{
			name: "SET with empty value",
			args: []string{"SET", "empty", ""},
			want: "+OK\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cmd.Execute(storage, tt.args)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Execute() = %q, want %q", got, tt.want)
			}

			// Verify the value was actually stored
			key := tt.args[1]
			expectedValue := tt.args[2]
			value, ok := storage.Get(key)
			if !ok {
				t.Errorf("Key %q was not stored", key)
			} else if value != expectedValue {
				t.Errorf("Stored value = %q, want %q", value, expectedValue)
			}
		})
	}
}

func TestSetCommand_Execute_ArgumentErrors(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	tests := []struct {
		name        string
		args        []string
		wantErr     bool
		errContains string
	}{
		{
			name:        "no arguments",
			args:        []string{"SET"},
			wantErr:     true,
			errContains: "wrong number of arguments",
		},
		{
			name:        "only key",
			args:        []string{"SET", "foo"},
			wantErr:     true,
			errContains: "wrong number of arguments",
		},
		{
			name:        "empty args",
			args:        []string{},
			wantErr:     true,
			errContains: "wrong number of arguments",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cmd.Execute(storage, tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && tt.errContains != "" {
				// Error should contain expected message
				if err == nil {
					t.Fatalf("Expected error containing %q, got nil", tt.errContains)
				}
				errMsg := err.Error()
				// Check if error message contains the expected substring
				found := false
				for i := 0; i <= len(errMsg)-len(tt.errContains); i++ {
					if errMsg[i:i+len(tt.errContains)] == tt.errContains {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Error message %q does not contain %q", errMsg, tt.errContains)
				}
			}
			if got != "" {
				t.Errorf("Execute() should return empty string on error, got %q", got)
			}
		})
	}
}

func TestSetCommand_Execute_Overwrite(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// Set initial value
	_, err := cmd.Execute(storage, []string{"SET", "key", "value1"})
	if err != nil {
		t.Fatalf("First Execute() error = %v", err)
	}

	// Verify it was stored
	value, _ := storage.Get("key")
	if value != "value1" {
		t.Errorf("After first SET, value = %q, want %q", value, "value1")
	}

	// Overwrite with new value
	_, err = cmd.Execute(storage, []string{"SET", "key", "value2"})
	if err != nil {
		t.Fatalf("Second Execute() error = %v", err)
	}

	// Verify it was overwritten
	value, _ = storage.Get("key")
	if value != "value2" {
		t.Errorf("After second SET, value = %q, want %q", value, "value2")
	}
}

func TestSetCommand_Execute_CaseInsensitiveCommand(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// The command name is in args[0], but our Execute doesn't validate case
	// It just uses args[1] and args[2] as key/value
	_, err := cmd.Execute(storage, []string{"set", "foo", "bar"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	value, ok := storage.Get("foo")
	if !ok {
		t.Fatal("Key was not stored")
	}
	if value != "bar" {
		t.Errorf("Value = %q, want %q", value, "bar")
	}
}

func TestSetCommand_Execute_PX(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// Set a key with 100ms expiry
	resp, err := cmd.Execute(storage, []string{"SET", "foo", "bar", "PX", "100"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if resp != "+OK\r\n" {
		t.Errorf("Execute() = %q, want '+OK\\r\\n'", resp)
	}

	// Verify value is set immediately
	value, ok := storage.Get("foo")
	if !ok || value != "bar" {
		t.Errorf("Key not set correctly: value=%q, ok=%v", value, ok)
	}

	// Wait for expiry
	time.Sleep(150 * time.Millisecond)

	// Key should be expired
	value, ok = storage.Get("foo")
	if ok {
		t.Errorf("Key should be expired, but got value=%q", value)
	}
}

func TestSetCommand_Execute_EX(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// Set a key with 1 second expiry
	resp, err := cmd.Execute(storage, []string{"SET", "mykey", "myvalue", "EX", "1"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if resp != "+OK\r\n" {
		t.Errorf("Execute() = %q, want '+OK\\r\\n'", resp)
	}

	// Verify value is set immediately
	value, ok := storage.Get("mykey")
	if !ok || value != "myvalue" {
		t.Errorf("Key not set correctly: value=%q, ok=%v", value, ok)
	}

	// Wait for expiry
	time.Sleep(1100 * time.Millisecond)

	// Key should be expired
	value, ok = storage.Get("mykey")
	if ok {
		t.Errorf("Key should be expired, but got value=%q", value)
	}
}

func TestSetCommand_Execute_NX(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// Set a new key with NX
	resp, err := cmd.Execute(storage, []string{"SET", "newkey", "value", "NX"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if resp != "+OK\r\n" {
		t.Errorf("Execute() with NX on new key = %q, want '+OK\\r\\n'", resp)
	}

	// Try to set existing key with NX
	resp, err = cmd.Execute(storage, []string{"SET", "newkey", "newvalue", "NX"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if resp != "$-1\r\n" {
		t.Errorf("Execute() with NX on existing key = %q, want null bulk string", resp)
	}

	// Verify original value is unchanged
	value, _ := storage.Get("newkey")
	if value != "value" {
		t.Errorf("Value was changed: value=%q, want 'value'", value)
	}
}

func TestSetCommand_Execute_XX(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// Try to set non-existent key with XX
	resp, err := cmd.Execute(storage, []string{"SET", "nonexistent", "value", "XX"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if resp != "$-1\r\n" {
		t.Errorf("Execute() with XX on non-existent key = %q, want null bulk string", resp)
	}

	// Set the key first
	storage.Set("mykey", "oldvalue")

	// Now set existing key with XX
	resp, err = cmd.Execute(storage, []string{"SET", "mykey", "newvalue", "XX"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if resp != "+OK\r\n" {
		t.Errorf("Execute() with XX on existing key = %q, want '+OK\\r\\n'", resp)
	}

	// Verify value was changed
	value, _ := storage.Get("mykey")
	if value != "newvalue" {
		t.Errorf("Value was not changed: value=%q, want 'newvalue'", value)
	}
}

func TestSetCommand_Execute_NX_With_PX(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// Set a new key with NX and PX
	resp, err := cmd.Execute(storage, []string{"SET", "newkey", "value", "NX", "PX", "100"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if resp != "+OK\r\n" {
		t.Errorf("Execute() = %q, want '+OK\\r\\n'", resp)
	}

	// Wait for expiry
	time.Sleep(150 * time.Millisecond)

	// Key should be expired
	_, ok := storage.Get("newkey")
	if ok {
		t.Error("Key should be expired")
	}
}

func TestSetCommand_Execute_NX_XX_Conflict(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// Try to use NX and XX together
	_, err := cmd.Execute(storage, []string{"SET", "key", "value", "NX", "XX"})
	if err == nil {
		t.Fatal("Expected error for NX and XX together, got nil")
	}
	if !contains(err.Error(), "NX and XX") {
		t.Errorf("Error message should mention NX and XX conflict, got: %v", err)
	}
}

func TestSetCommand_Execute_Invalid_Expiry(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	tests := []struct {
		name        string
		args        []string
		errContains string
	}{
		{
			name:        "PX without value",
			args:        []string{"SET", "key", "value", "PX"},
			errContains: "syntax error",
		},
		{
			name:        "PX with negative value",
			args:        []string{"SET", "key", "value", "PX", "-100"},
			errContains: "out of range",
		},
		{
			name:        "PX with non-numeric value",
			args:        []string{"SET", "key", "value", "PX", "abc"},
			errContains: "not an integer",
		},
		{
			name:        "EX with negative value",
			args:        []string{"SET", "key", "value", "EX", "-10"},
			errContains: "out of range",
		},
		{
			name:        "unknown option",
			args:        []string{"SET", "key", "value", "UNKNOWN"},
			errContains: "syntax error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := cmd.Execute(storage, tt.args)
			if err == nil {
				t.Fatalf("Expected error, got nil")
			}
			if !contains(err.Error(), tt.errContains) {
				t.Errorf("Error message should contain %q, got: %v", tt.errContains, err)
			}
		})
	}
}

func TestSetCommand_Execute_CaseInsensitive_Options(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &SetCommand{}

	// Test lowercase options
	_, err := cmd.Execute(storage, []string{"SET", "foo", "bar", "px", "100"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	// Verify key was set
	value, ok := storage.Get("foo")
	if !ok || value != "bar" {
		t.Errorf("Key not set correctly")
	}

	// Test mixed case
	storage.Delete("foo")
	_, err = cmd.Execute(storage, []string{"SET", "foo", "bar", "Nx"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	value, ok = storage.Get("foo")
	if !ok || value != "bar" {
		t.Errorf("Key not set correctly with Nx")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
