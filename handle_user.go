package main

import (
	"context"
	"errors"
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/jhopkins2/gator/internal/database"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("Args Error: Only one argument is required")
	}

	username := cmd.args[0]

	userParams := database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: username,
	}

	newUser, dbErr := s.db.CreateUser(context.Background(), userParams)
	if dbErr != nil {
		return fmt.Errorf("User Creation Error: %v", dbErr)
	}

	setErr := s.cfg.SetUser(username)
	if setErr != nil {
		return setErr
	}

	fmt.Printf("UUID: %v\tUsername: %s\tCreated: %v\tUpdated: %v\n", newUser.ID, newUser.Name, newUser.CreatedAt, newUser.UpdatedAt)

	return nil
}

func handlerLogin(s *state, cmd command) error {
	
	if len(cmd.args) == 0 {
		return errors.New("Empty Args Error: No username provided")
	}

	user, userErr := s.db.GetUser(context.Background(), cmd.args[0])
	if userErr != nil {
		return fmt.Errorf("User Not Found Error: %v", userErr)
	}

	setError := s.cfg.SetUser(user.Name)
	if setError != nil{
		return setError
	}

	fmt.Println("User has been set.")

	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) > 0 {
		return errors.New("Args Error: Too many arguments provided")
	}

	resetErr := s.db.ResetUsers(context.Background())
	if resetErr != nil {
		return fmt.Errorf("Reset Error: %v", resetErr)
	}

	fmt.Println("Users has been reset")

	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	if len(cmd.args) > 0 {
		return errors.New("Args Error: Too many arguments provided")
	}

	users, userErr := s.db.GetUsers(context.Background())
	if userErr != nil {
		return fmt.Errorf("User List Error: %v", userErr)
	}

	currentUser := s.cfg.CurrentUserName

	for _, user := range users {
		if user.Name == currentUser{
			fmt.Printf("%s (current)\n", user.Name)
		}else {
			fmt.Println(user.Name)
		}
	}

	return nil
}
