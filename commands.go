package main

import (
	"errors"
)

type command struct{
	name	string
	args	[]string
}

type commands struct{
	cmdMap	map[string]func(s *state, cmd command) error
}

func (c *commands) run(s *state, cmd command) error {
	cmdHandler, ok := c.cmdMap[cmd.name]
	if !ok {
		return errors.New("Command Error: No command handler defined.")
	}

	cmdErr := cmdHandler(s, cmd)
	if cmdErr != nil {
		return cmdErr
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmdMap[name] = f
}
