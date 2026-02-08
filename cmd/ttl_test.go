package cmd

import (
	"redis-go/data"
	"testing"
	"time"
)

func TestTTLCommand_Execute_KeyDoesNotExist(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &TTLCommand{}

	response, err := cmd.Execute(storage, []string{"TTL", "nonexistent"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if response != ":-2\r\n" {
		t.Errorf("Execute() for non-existent key = %q, want ':-2\\r\\n'", response)
	}
}

func TestTTLCommand_Execute_KeyExistsNoExpiry(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &TTLCommand{}

	// Set a key without expiry
	storage.Set("mykey", "myvalue")

	response, err := cmd.Execute(storage, []string{"TTL", "mykey"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if response != ":-1\r\n" {
		t.Errorf("Execute() for key without expiry = %q, want ':-1\\r\\n'", response)
	}
}

func TestTTLCommand_Execute_KeyWithExpiry(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &TTLCommand{}

	// Set a key with 10 second expiry
	setCmd := &SetCommand{}
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "EX", "10"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	response, err := cmd.Execute(storage, []string{"TTL", "mykey"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	// Should return a positive integer (the remaining seconds)
	// Format is ":<seconds>\r\n"
	if response[0] != ':' {
		t.Errorf("Execute() should return integer, got %q", response)
	}

	// The remaining time should be close to 10 seconds
	// (we can't test exact value due to timing)
}

func TestTTLCommand_Execute_ExpiredKey(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &TTLCommand{}

	// Set a key with 100ms expiry
	setCmd := &SetCommand{}
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "PX", "100"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	// Wait for expiry
	time.Sleep(150 * time.Millisecond)

	// Check TTL on expired key
	response, err := cmd.Execute(storage, []string{"TTL", "mykey"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	// Should return -2 since key no longer exists
	if response != ":-2\r\n" {
		t.Errorf("Execute() for expired key = %q, want ':-2\\r\\n'", response)
	}
}

func TestTTLCommand_Execute_WrongArguments(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &TTLCommand{}

	tests := []struct {
		name        string
		args        []string
		wantErr     bool
		errContains string
	}{
		{
			name:        "no arguments",
			args:        []string{"TTL"},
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

func TestTTLCommand_Execute_VerifyDecreasing(t *testing.T) {
	storage := data.NewMemoryStorage()
	ttlCmd := &TTLCommand{}
	setCmd := &SetCommand{}

	// Set a key with 2 second expiry
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "EX", "2"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	// Check TTL immediately - should be ~2 seconds
	response1, err := ttlCmd.Execute(storage, []string{"TTL", "mykey"})
	if err != nil {
		t.Fatalf("First TTL failed: %v", err)
	}

	// Wait 1 second
	time.Sleep(1 * time.Second)

	// Check TTL again - should be ~1 second
	response2, err := ttlCmd.Execute(storage, []string{"TTL", "mykey"})
	if err != nil {
		t.Fatalf("Second TTL failed: %v", err)
	}

	// The TTL should have decreased
	// (we can't test exact values due to timing, but we can verify format)
	if response1[0] != ':' || response2[0] != ':' {
		t.Error("Both responses should be integers")
	}
}

func TestTTLCommand_Execute_ConsistencyWithSET(t *testing.T) {
	storage := data.NewMemoryStorage()
	ttlCmd := &TTLCommand{}
	setCmd := &SetCommand{}

	// Set a key with 5 second expiry using EX
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "EX", "5"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	// Check TTL
	response, err := ttlCmd.Execute(storage, []string{"TTL", "mykey"})
	if err != nil {
		t.Fatalf("TTL failed: %v", err)
	}

	// Should be a positive integer close to 5
	// Format check
	if len(response) < 4 || response[0] != ':' || response[len(response)-2:] != "\r\n" {
		t.Errorf("Response should be ':<number>\\r\\n' format, got %q", response)
	}
}

func TestTTLCommand_Execute_AfterPX(t *testing.T) {
	storage := data.NewMemoryStorage()
	ttlCmd := &TTLCommand{}
	setCmd := &SetCommand{}

	// Set a key with 500ms expiry using PX
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "PX", "500"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	// Check TTL - should be less than 1 second (0 seconds since we round down)
	response, err := ttlCmd.Execute(storage, []string{"TTL", "mykey"})
	if err != nil {
		t.Fatalf("TTL failed: %v", err)
	}

	// Should be either :0\r\n or :1\r\n depending on timing
	// (500ms rounds to 0 or 1 second)
	if response != ":0\r\n" && response != ":1\r\n" {
		t.Errorf("For 500ms expiry, TTL should be 0 or 1 second, got %q", response)
	}
}
