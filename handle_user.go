package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	
	if len(cmd.args) == 0 {
		return errors.New("Empty Args Error: No username provided")
	}

	setError := s.cfg.SetUser(cmd.args[0])
	if setError != nil{
		return setError
	}

	fmt.Println("User has been set.")

	return nil
}
