package cmd

import (
	"redis-go/data"
	"testing"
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
