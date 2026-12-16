package main

import (
	"context"
	"fmt"

	"blog_aggregator/internal/database"
)

// middlewareLoggedIn wraps a handler that requires a logged-in user.
// It resolves the current user once and passes it to the wrapped handler.
func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("get current user: %w", err)
		}

		return handler(s, cmd, user)
	}
}
