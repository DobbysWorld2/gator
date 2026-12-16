package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"blog_aggregator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("a time between requests is required")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("parse time between requests: %w", err)
	}

	if timeBetweenRequests <= 0 {
		return errors.New("time between requests must be greater than 0")
	}

	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) {
	ctx := context.Background()

	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		log.Printf("error getting next feed to fetch: %v", err)
		return
	}

	if err := s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
		log.Printf("error marking feed %s as fetched: %v", feed.Name, err)
		return
	}

	rssFeed, err := fetchFeed(ctx, feed.URL)
	if err != nil {
		log.Printf("error fetching feed %s: %v", feed.Name, err)
		return
	}

	for _, item := range rssFeed.Channel.Item {
		now := time.Now()
		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   now,
			UpdatedAt:   now,
			Title:       item.Title,
			URL:         item.Link,
			Description: item.Description,
			PublishedAt: parsePublishedAt(item.PubDate, now),
			FeedID:      feed.ID,
		}

		if _, err := s.db.CreatePost(ctx, params); err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				// Post URL already exists; ignore duplicates.
				continue
			}
			log.Printf("error creating post %q from feed %s: %v", item.Title, feed.Name, err)
		}
	}
}

func parsePublishedAt(pubDate string, fallback time.Time) time.Time {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
		time.RFC3339Nano,
		"Mon, 2 Jan 2006 15:04:05 MST",
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02 15:04:05",
	}

	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, pubDate); err == nil {
			return parsed
		}
	}

	log.Printf("unable to parse published date %q; using current time", pubDate)
	return fallback
}
