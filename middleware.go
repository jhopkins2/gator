package main

import (
	"fmt"
	"context"
	"github.com/jhopkins2/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {

	return func (s *state, cmd command) error {
		user, userErr := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if userErr != nil {
			return fmt.Errorf("middleware Err: Unable to login user -> %w", userErr)
		}
		return handler(s, cmd, user)
	}
}
