package cmd

import (
	"fmt"
	"redis-go/data"
	"redis-go/resp"
	"time"
)

type PTTLCommand struct{}

// PTTL key - Returns remaining time to live in milliseconds
// Returns -2 if key doesn't exist
// Returns -1 if key exists but has no expiry set
// Returns remaining time in milliseconds if key has expiry set
func (c *PTTLCommand) Execute(storage data.Storage, args []string) (string, error) {
	if len(args) < 2 {
		return "", fmt.Errorf("-ERR wrong number of arguments for 'PTTL' command\r\n")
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

	remainingMillis := int64(remaining.Milliseconds())
	if float64(remaining.Milliseconds())-float64(remainingMillis) > 0 {
		// Round up if there's fractional part
		remainingMillis++
	}

	return resp.EncodeInteger(remainingMillis), nil
}
