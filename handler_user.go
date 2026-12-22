package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vlakevas/rss-gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return usageError(cmd, "<name>")
	}
	userName := cmd.Args[0]

	_, err := s.db.GetUser(context.Background(), userName)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("user %q not found (register first: gator register %s)", userName, userName)
	}
	if err != nil {
		return fmt.Errorf("couldn't get user %q: %w", userName, err)
	}

	if err := s.cfg.SetUser(userName); err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("Logged in as %q\n", userName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return usageError(cmd, "<name>")
	}
	userName := cmd.Args[0]

	params := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      userName,
	}

	_, err := s.db.CreateUser(context.Background(), params)
	if isUniqueViolation(err) {
		return fmt.Errorf("user %q already exists", userName)
	}
	if err != nil {
		return fmt.Errorf("couldn't create user %q: %w", userName, err)
	}

	if err := s.cfg.SetUser(userName); err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("Registered %q and logged in\n", userName)
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return usageError(cmd, "")
	}

	if err := s.db.ResetUsers(context.Background()); err != nil {
		return fmt.Errorf("couldn't reset database: %w", err)
	}

	// The logged-in user was just deleted, so log out to avoid a stale config.
	if err := s.cfg.SetUser(""); err != nil {
		return fmt.Errorf("database was reset, but couldn't clear current user: %w", err)
	}

	fmt.Println("Database reset: all users, feeds, follows and posts deleted. Logged out.")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return usageError(cmd, "")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get users: %w", err)
	}

	if len(users) == 0 {
		fmt.Println("No users yet. Add one: gator register <name>")
		return nil
	}

	fmt.Println("Users:")
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("  * %s (current)\n", user.Name)
		} else {
			fmt.Printf("  * %s\n", user.Name)
		}
	}
	return nil
}
