package cmd

import (
	"fmt"
	"redis-go/data"
	"testing"
)

func TestGetCommand_Execute_Found(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &GetCommand{}

	// Set up test data
	storage.Set("foo", "bar")
	storage.Set("hello", "world")
	storage.Set("number", "42")

	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "GET foo",
			args: []string{"GET", "foo"},
			want: "$3\r\nbar\r\n",
		},
		{
			name: "GET hello",
			args: []string{"GET", "hello"},
			want: "$5\r\nworld\r\n",
		},
		{
			name: "GET number",
			args: []string{"GET", "number"},
			want: "$2\r\n42\r\n",
		},
		{
			name: "GET empty string value",
			args: []string{"GET", "empty"},
			want: "$0\r\n\r\n",
		},
	}

	// Add empty string value
	storage.Set("empty", "")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cmd.Execute(storage, tt.args)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Execute() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetCommand_Execute_NotFound(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &GetCommand{}

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "GET non-existent key",
			args: []string{"GET", "nonexistent"},
		},
		{
			name: "GET random key",
			args: []string{"GET", "randomkey123"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cmd.Execute(storage, tt.args)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got != "$-1\r\n" {
				t.Errorf("Execute() = %q, want %q (null bulk string)", got, "$-1\r\n")
			}
		})
	}
}

func TestGetCommand_Execute_ArgumentErrors(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &GetCommand{}

	tests := []struct {
		name        string
		args        []string
		wantErr     bool
		errContains string
	}{
		{
			name:        "no arguments",
			args:        []string{"GET"},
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

func TestGetCommand_Execute_AfterSet(t *testing.T) {
	storage := data.NewMemoryStorage()
	setCmd := &SetCommand{}
	getCmd := &GetCommand{}

	// Set a value
	setResp, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}
	if setResp != "+OK\r\n" {
		t.Errorf("SET response = %q, want %q", setResp, "+OK\r\n")
	}

	// Get the value
	getResp, err := getCmd.Execute(storage, []string{"GET", "mykey"})
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	if getResp != "$7\r\nmyvalue\r\n" {
		t.Errorf("GET response = %q, want %q", getResp, "$7\r\nmyvalue\r\n")
	}
}

func TestGetCommand_Execute_SpecialCharacters(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &GetCommand{}

	// Set values with special characters
	testCases := []struct {
		key   string
		value string
	}{
		{"space", "hello world"},
		{"newline", "line1\nline2"},
		{"tab", "col1\tcol2"},
		{"quote", `say "hello"`},
	}

	for _, tc := range testCases {
		t.Run(tc.key, func(t *testing.T) {
			storage.Set(tc.key, tc.value)

			got, err := cmd.Execute(storage, []string{"GET", tc.key})
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			// Verify it's a properly formatted bulk string
			expected := fmt.Sprintf("$%d\r\n%s\r\n", len(tc.value), tc.value)
			if got != expected {
				t.Errorf("Execute() = %q, want %q", got, expected)
			}
		})
	}
}
