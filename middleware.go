package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vlakevas/rss-gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		if s.cfg.CurrentUserName == "" {
			return errors.New("not logged in; run: gator login <name>")
		}
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("logged-in user %q no longer exists; run: gator login <name>", s.cfg.CurrentUserName)
		}
		if err != nil {
			return fmt.Errorf("couldn't get current user %q: %w", s.cfg.CurrentUserName, err)
		}
		return handler(s, cmd, user)
	}
}
