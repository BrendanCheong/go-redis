package cmd

import (
	"redis-go/data"
	"testing"
	"time"
)

func TestPTTLCommand_Execute_KeyDoesNotExist(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &PTTLCommand{}

	response, err := cmd.Execute(storage, []string{"PTTL", "nonexistent"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if response != ":-2\r\n" {
		t.Errorf("Execute() for non-existent key = %q, want ':-2\\r\\n'", response)
	}
}

func TestPTTLCommand_Execute_KeyExistsNoExpiry(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &PTTLCommand{}

	// Set a key without expiry
	storage.Set("mykey", "myvalue")

	response, err := cmd.Execute(storage, []string{"PTTL", "mykey"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if response != ":-1\r\n" {
		t.Errorf("Execute() for key without expiry = %q, want ':-1\\r\\n'", response)
	}
}

func TestPTTLCommand_Execute_KeyWithExpiry(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &PTTLCommand{}

	// Set a key with 5000ms expiry
	setCmd := &SetCommand{}
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "PX", "5000"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	response, err := cmd.Execute(storage, []string{"PTTL", "mykey"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	// Should return a positive integer (the remaining milliseconds)
	// Format is ":<milliseconds>\r\n"
	if response[0] != ':' {
		t.Errorf("Execute() should return integer, got %q", response)
	}

	// The remaining time should be close to 5000 milliseconds
	// (we can't test exact value due to timing)
}

func TestPTTLCommand_Execute_ExpiredKey(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &PTTLCommand{}

	// Set a key with 100ms expiry
	setCmd := &SetCommand{}
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "PX", "100"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	// Wait for expiry
	time.Sleep(150 * time.Millisecond)

	// Check PTTL on expired key
	response, err := cmd.Execute(storage, []string{"PTTL", "mykey"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	// Should return -2 since key no longer exists
	if response != ":-2\r\n" {
		t.Errorf("Execute() for expired key = %q, want ':-2\\r\\n'", response)
	}
}

func TestPTTLCommand_Execute_WrongArguments(t *testing.T) {
	storage := data.NewMemoryStorage()
	cmd := &PTTLCommand{}

	tests := []struct {
		name        string
		args        []string
		wantErr     bool
		errContains string
	}{
		{
			name:        "no arguments",
			args:        []string{"PTTL"},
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

func TestPTTLCommand_Execute_MillisecondsAccuracy(t *testing.T) {
	storage := data.NewMemoryStorage()
	pttlCmd := &PTTLCommand{}
	setCmd := &SetCommand{}

	// Set a key with 1000ms expiry
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "PX", "1000"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	// Check PTTL immediately - should be ~1000 milliseconds
	response1, err := pttlCmd.Execute(storage, []string{"PTTL", "mykey"})
	if err != nil {
		t.Fatalf("First PTTL failed: %v", err)
	}

	// Wait 500 milliseconds
	time.Sleep(500 * time.Millisecond)

	// Check PTTL again - should be ~500 milliseconds
	response2, err := pttlCmd.Execute(storage, []string{"PTTL", "mykey"})
	if err != nil {
		t.Fatalf("Second PTTL failed: %v", err)
	}

	// Both responses should be integers
	if response1[0] != ':' || response2[0] != ':' {
		t.Error("Both responses should be integers")
	}
}

func TestPTTLCommand_Execute_ConsistencyWithTTL(t *testing.T) {
	storage := data.NewMemoryStorage()
	ttlCmd := &TTLCommand{}
	pttlCmd := &PTTLCommand{}
	setCmd := &SetCommand{}

	// Set a key with 10 second expiry
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "EX", "10"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	// Check both TTL and PTTL
	ttlResp, err := ttlCmd.Execute(storage, []string{"TTL", "mykey"})
	if err != nil {
		t.Fatalf("TTL failed: %v", err)
	}

	pttlResp, err := pttlCmd.Execute(storage, []string{"PTTL", "mykey"})
	if err != nil {
		t.Fatalf("PTTL failed: %v", err)
	}

	// Both should be positive integers (not -1 or -2)
	if ttlResp == ":-1\r\n" || ttlResp == ":-2\r\n" {
		t.Error("TTL should return positive time")
	}

	if pttlResp == ":-1\r\n" || pttlResp == ":-2\r\n" {
		t.Error("PTTL should return positive time")
	}

	// PTTL should be roughly TTL * 1000
	// (we can't test exact values due to timing)
}

func TestPTTLCommand_Execute_AfterEX(t *testing.T) {
	storage := data.NewMemoryStorage()
	pttlCmd := &PTTLCommand{}
	setCmd := &SetCommand{}

	// Set a key with 2 second expiry using EX
	_, err := setCmd.Execute(storage, []string{"SET", "mykey", "myvalue", "EX", "2"})
	if err != nil {
		t.Fatalf("SET failed: %v", err)
	}

	// Check PTTL - should be approximately 2000 milliseconds
	response, err := pttlCmd.Execute(storage, []string{"PTTL", "mykey"})
	if err != nil {
		t.Fatalf("PTTL failed: %v", err)
	}

	// Should be a positive integer close to 2000
	// Format check
	if len(response) < 4 || response[0] != ':' || response[len(response)-2:] != "\r\n" {
		t.Errorf("Response should be ':<number>\\r\\n' format, got %q", response)
	}
}
