package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"blog_aggregator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := int32(2)

	if len(cmd.args) > 1 {
		return errors.New("at most one limit may be provided")
	}

	if len(cmd.args) == 1 {
		parsed, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("parse limit: %w", err)
		}
		if parsed < 1 {
			return errors.New("limit must be greater than 0")
		}
		limit = int32(parsed)
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}

	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return fmt.Errorf("get posts for user: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("%s\n%s\nPublished: %s\n\n",
			post.Title,
			post.URL,
			post.PublishedAt.Format("2006-01-02 15:04:05"),
		)
	}

	return nil
}
