package cmd

import (
	"fmt"
	"redis-go/data"
	"redis-go/resp"
)

type GetCommand struct{}

func (c *GetCommand) Execute(storage data.Storage, args []string) (string, error) {
	if len(args) < 2 {
		return "", fmt.Errorf("-ERR wrong number of arguments for 'GET' command\r\n")
	}
	key := args[1]
	value, ok := storage.Get(key)
	if !ok {
		return resp.EncodeNullBulkString(), nil
	}
	return resp.EncodeBulkString(value), nil
}
