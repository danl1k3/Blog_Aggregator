package main

import (
	"fmt"
	"github.com/danl1k3/blog_gator/internal/database"
	"time"
	"github.com/google/uuid"
	"context"
)


func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("Error, you must specify username!")
	}
	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("Error setting the User")
	}
	s.cfg.SetUser(user.Name)
	fmt.Printf("Username has set to %s\n", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("Error, you must specify the username")
	}

	//Make Request to DB
	params := database.CreateUserParams{ID: uuid.New(),CreatedAt: time.Now(),UpdatedAt: time.Now(), Name: cmd.args[0]}
	user, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return fmt.Errorf("Error while registering the user: %v\n", err)
	}
	
	// Set the User
	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("Error setting user in registration: %v", err)
	}
	fmt.Printf("Username has set to %s\n", user.Name)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Error while delete: %v", err)
	}
	fmt.Println("Deleted all records from users")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		fmt.Errorf("Error while listing users: %v", err)
	}
	if len(users) < 1 {
		fmt.Println("No users yet...")
		return nil
	}
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
			continue
		}
		fmt.Printf("* %s\n", user.Name)
	}
	return nil
}
