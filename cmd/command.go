package cmd

import "redis-go/data"

type Command interface {
	Execute(storage data.Storage, args []string) (string, error)
}
