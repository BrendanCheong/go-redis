package cmd

import (
	"fmt"
	"redis-go/data"
	"redis-go/resp"
	"time"
)

type TTLCommand struct{}

// TTL key - Returns remaining time to live in seconds
// Returns -2 if key doesn't exist
// Returns -1 if key exists but has no expiry set
// Returns remaining time in seconds if key has expiry set
func (c *TTLCommand) Execute(storage data.Storage, args []string) (string, error) {
	if len(args) < 2 {
		return "", fmt.Errorf("-ERR wrong number of arguments for 'TTL' command\r\n")
	}

	key := args[1]

	// Also handles expired keys by deleting them
	if !storage.Exists(key) {
		return resp.EncodeInteger(-2), nil
	}

	expiryTime, hasExpiry := storage.GetExpiry(key)
	if !hasExpiry {
		return resp.EncodeInteger(-1), nil
	}

	now := time.Now()
	remaining := expiryTime.Sub(now)

	// Check if already expired (edge case: race condition)
	if remaining <= 0 {
		// Key has expired between Exists() and GetExpiry()
		storage.Delete(key)
		return resp.EncodeInteger(-2), nil
	}

	remainingSeconds := int64(remaining.Seconds())
	if remaining.Seconds()-float64(remainingSeconds) > 0 {
		// Round up to next second if there's any fractional part
		remainingSeconds++
	}

	return resp.EncodeInteger(remainingSeconds), nil
}
