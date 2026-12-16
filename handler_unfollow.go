package main

import (
	"context"
	"errors"
	"fmt"

	"blog_aggregator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return errors.New("a feed URL is required")
	}

	ctx := context.Background()

	feed, err := s.db.GetFeedByURL(ctx, cmd.args[0])
	if err != nil {
		return fmt.Errorf("get feed by URL: %w", err)
	}

	params := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	if err := s.db.DeleteFeedFollow(ctx, params); err != nil {
		return fmt.Errorf("delete feed follow: %w", err)
	}

	fmt.Printf("unfollowed %s\n", feed.Name)
	return nil
}
