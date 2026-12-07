package main

import (
	"fmt"
	"context"
	"github.com/google/uuid"
	"time"
	"errors"
	"github.com/danl1k3/blog_gator/internal/database"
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
	fmt.Printf("Added %s to %s feed", feed.Name, user.Name)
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
		return fmt.Errorf("Error trying to get next feed: %v", err)
	}
	
	markFeedParams := database.MarkFeedFetchedParams{ID: nextFeed.ID}
	_, err = s.db.MarkFeedFetched(context.Background(), markFeedParams)
	if err != nil {
		return fmt.Errorf("Error marking feed as fetched: %v", err)
	}
		
	ptr_feed, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return fmt.Errorf("Cannot fetch feed: %v", err)
	}
	feed := *ptr_feed

	fmt.Printf("--- Feed: %s ---\n", feed.Channel.Title)
	fmt.Printf("Link: %s\n", feed.Channel.Link)
	fmt.Printf("Description: %s\n\n", feed.Channel.Description)

	fmt.Println("Posts:")
	for _, item := range feed.Channel.Item {
    		fmt.Printf("  * %s\n", item.Title)
    		fmt.Printf("    Link: %s\n", item.Link)
    		fmt.Printf("    Published: %s\n", item.PubDate)
    		fmt.Println()
	}
	return nil

}
