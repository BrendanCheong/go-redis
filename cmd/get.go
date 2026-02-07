package cmd

import "redis-go/data"

type SetCommand struct{}

func (c *SetCommand) Execute(storage data.Storage, args []string) (string, error)
