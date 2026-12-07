package main

import (
	"fmt"
	"context"
	"github.com/google/uuid"
	"time"
	"errors"
	"github.com/danl1k3/blog_gator/internal/database"
	"database/sql"
	"log"
	"strings"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return errors.New("Not enough arguments")
	}
	feedName := cmd.args[0]
	feedUrl := cmd.args[1]
		
	// Create new feed
	feedParams := database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(), 
		UpdatedAt: time.Now(),
		Name: feedName,
		Url: feedUrl,
		UserID: user.ID,
	}
	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		fmt.Errorf("Error while creating feed: %v", err)
	}
	fmt.Printf("%+v\n", feed)

	// Add to FeedFollows
	feedFollowsParams := database.CreateFeedFollowParams{
						ID: uuid.New(),
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
						UserID: user.ID,
						FeedID: feed.ID,
					}
	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowsParams)
	if err != nil {
		return fmt.Errorf("Failed to create feed: %v", err)
	}
	fmt.Printf("Added %s to %s feed\n", feed.Name, user.Name)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("Error while getting feeds: %v", err)
	}
	for _, feed := range feeds {
		fmt.Printf("%+v\n", feed)
	}
	return nil
}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("error trying to get next feed: %w", err)
	}

	markFeedParams := database.MarkFeedFetchedParams{ID: nextFeed.ID}
	_, err = s.db.MarkFeedFetched(context.Background(), markFeedParams)
	if err != nil {
		return fmt.Errorf("error marking feed as fetched: %w", err)
	}

	feedData, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return fmt.Errorf("error scraping feed %s (%s): %v", nextFeed.Name, nextFeed.Url, err)
	}

	for _, item := range feedData.Channel.Item {
		publishedAt := sql.NullTime{}
		if t, err := time.Parse(time.RFC1123Z, item.PubDate); err == nil {
			publishedAt = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}

		createPostParams := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			FeedID:      nextFeed.ID,
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{
      				String: item.Description,
        			Valid:  item.Description != "",
    			},
			PublishedAt: publishedAt,
		}

		_, err = s.db.CreatePost(context.Background(), createPostParams)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("couldn't create post: %v", err)
			continue
		}
	}

	return nil
}

