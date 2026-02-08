package cmd

import (
	"fmt"
	"redis-go/data"
	"redis-go/resp"
)

type SetCommand struct{}

// SET key value
// execute sets the value for a given key in the storage.
// It expects args to contain exactly two elements: the key and the value.
func (c *SetCommand) Execute(storage data.Storage, args []string) (string, error) {
	if len(args) < 3 {
		return "", fmt.Errorf("-ERR wrong number of arguments for 'SET' command\r\n")
	}
	key, value := args[1], args[2]
	err := storage.Set(key, value)
	if err != nil {
		return "", fmt.Errorf("-ERR failed to set key '%s': %v\r\n", key, err)
	}
	return resp.EncodeSimpleString("OK"), nil
}
