package main

import (
	"fmt"
	"context"
	"github.com/google/uuid"
	"time"
	"errors"
	"github.com/danl1k3/blog_gator/internal/database"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return errors.New("Not enough arguments")
	}
	feedName := cmd.args[0]
	feedUrl := cmd.args[1]
	userName := s.cfg.CurrentUserName
	
	// Get user from DB
	user, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		return fmt.Errorf("Failed to retrieve user with name: %s, Error: %v", userName, err)
	}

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
