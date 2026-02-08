package cmd

import (
	"fmt"
	"redis-go/data"
	"redis-go/resp"
	"strconv"
	"strings"
	"time"
)

type SetCommand struct{}

// SET key value [NX | XX] [EX seconds | PX milliseconds | EXAT timestamp | PXAT timestamp]
// NX -- Only set the key if it does not already exist.
// XX -- Only set the key if it already exists.
// PX milliseconds -- Set the specified expire time, in milliseconds (a positive integer).
// EXAT timestamp-seconds -- Set the specified Unix time at which the key will expire, in seconds (a positive integer).
// PXAT timestamp-milliseconds -- Set the specified Unix time at which the key will expire, in milliseconds (a positive integer).
func (c *SetCommand) Execute(storage data.Storage, args []string) (string, error) {
	if len(args) < 3 {
		return "", fmt.Errorf("-ERR wrong number of arguments for 'SET' command\r\n")
	}

	key, value := args[1], args[2]

	// Parse options
	var hasNX, hasXX bool
	var expiry *time.Time
	var err error

	// Start parsing options from index 3, which is after key and value
	i := 3
	for i < len(args) {
		opt := strings.ToUpper(args[i])

		switch opt {
		case "NX":
			hasNX = true
			i++
		case "XX":
			hasXX = true
			i++
		case "EX":
			if i+1 >= len(args) {
				return "", fmt.Errorf("-ERR syntax error\r\n")
			}
			seconds, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil || seconds <= 0 {
				return "", fmt.Errorf("-ERR value is not an integer or out of range\r\n")
			}
			expr := time.Now().Add(time.Duration(seconds) * time.Second)
			expiry = &expr
			i += 2
		case "PX":
			if i+1 >= len(args) {
				return "", fmt.Errorf("-ERR syntax error\r\n")
			}
			milliseconds, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil || milliseconds <= 0 {
				return "", fmt.Errorf("-ERR value is not an integer or out of range\r\n")
			}
			expr := time.Now().Add(time.Duration(milliseconds) * time.Millisecond)
			expiry = &expr
			i += 2
		case "EXAT":
			if i+1 >= len(args) {
				return "", fmt.Errorf("-ERR syntax error\r\n")
			}
			seconds, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil || seconds <= 0 {
				return "", fmt.Errorf("-ERR value is not an integer or out of range\r\n")
			}
			expr := time.Unix(seconds, 0)
			expiry = &expr
			i += 2
		case "PXAT":
			if i+1 >= len(args) {
				return "", fmt.Errorf("-ERR syntax error\r\n")
			}
			milliseconds, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil || milliseconds <= 0 {
				return "", fmt.Errorf("-ERR value is not an integer or out of range\r\n")
			}
			// Convert milliseconds to seconds + nanoseconds
			seconds := milliseconds / 1000
			nanoseconds := (milliseconds % 1000) * 1_000_000
			expr := time.Unix(seconds, nanoseconds)
			expiry = &expr
			i += 2
		default:
			return "", fmt.Errorf("-ERR syntax error\r\n")
		}
	}

	// Check for conflicting options
	if hasNX && hasXX {
		return "", fmt.Errorf("-ERR NX and XX options at the same time are not compatible\r\n")
	}

	// Check NX/XX conditions
	if hasNX && storage.Exists(key) {
		return resp.EncodeNullBulkString(), nil
	}
	if hasXX && !storage.Exists(key) {
		return resp.EncodeNullBulkString(), nil
	}

	// Set the value
	err = storage.Set(key, value)
	if err != nil {
		return "", fmt.Errorf("-ERR failed to set key '%s': %v\r\n", key, err)
	}

	// Set expiry if provided
	if expiry != nil {
		storage.SetExpiry(key, *expiry)
	}

	return resp.EncodeSimpleString("OK"), nil
}
