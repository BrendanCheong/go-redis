package cmd

import "redis-go/data"

type GetCommand struct{}

func (c *GetCommand) Execute(storage data.Storage, args []string) (string, error)
