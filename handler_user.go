package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/vlakevas/rss-gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("<%s> expects only 1 argument", cmd.Name)
	}

	userName := cmd.Args[0]

	if _, err := s.db.GetUser(context.Background(), userName); err != nil {
		return err
	}

	if err := s.cfg.SetUser(userName); err != nil {
		return err
	}

	fmt.Printf("You are logged in as <%s>\n", userName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("<%s> expects only 1 argument", cmd.Name)
	}

	userName := cmd.Args[0]

	user := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      userName,
	}

	if _, err := s.db.CreateUser(context.Background(), user); err != nil {
		return fmt.Errorf("couldn't create user: %w", err)
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Println(user.Name)
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("<%s> doesn't take arguments", cmd.Name)
	}

	if err := s.db.ResetUsers(context.Background()); err != nil {
		return fmt.Errorf("couldn't reset users: %w", err)
	}
	fmt.Println("The users table has been succesfully wiped")

	return nil
}

func handlerUsers(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("<%s> doesn't take arguments", cmd.Name)
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get users: %w", err)
	}
	for _, user := range users {
		outputString := fmt.Sprintf("* %s", user.Name)
		if user.Name == s.cfg.CurrentUserName {
			outputString += " (current)"
		}
		fmt.Println(outputString)
	}

	return nil
}
