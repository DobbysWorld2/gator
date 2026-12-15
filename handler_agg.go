package main

import (
	"context"
	"fmt"
)

func handlerAgg(s *state, cmd command) error {
	feed, err := fetchFeed(
		context.Background(),
		"https://www.wagslane.dev/index.xml",
	)
	if err != nil {
		return fmt.Errorf("fetch RSS feed: %w", err)
	}

	fmt.Printf("%+v\n", feed)
	return nil
}
