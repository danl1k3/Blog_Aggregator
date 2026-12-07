package main

import (
	"fmt"
	"github.com/danl1k3/blog_gator/internal/database"
	"errors"
	"github.com/google/uuid"
	"context"
	"time"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("You should specify the argument!")
	}
	url := cmd.args[0]

	// DB calls
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Error while retrieving feed by url: %v", err)
	}
	
	// Main DB call
	followParams := database.CreateFeedFollowParams{
						ID: uuid.New(),
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
						UserID: user.ID,
						FeedID: feed.ID,
					}
	_, err = s.db.CreateFeedFollow(context.Background(), followParams)
	if err != nil {
		return fmt.Errorf("Error writing to follow_feed: %v", err)
	}
	
	fmt.Printf("%s now follow %s\n", user.Name, feed.Name)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) > 1 {
		return errors.New("This command doesnt take arguments!")
	}
		
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Error retrieving feed for %s: %v", user.Name, err)
	}
	fmt.Println("Your feed contains:")
	for _, feed := range feeds {
		fmt.Printf("%s\n", feed.Name)
	} 
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("You need specify link!")
	}
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.args[0]) 
	if err != nil {
		return fmt.Errorf("Error retrieving feed", err)
	}
	
	params := database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID}
	_, err = s.db.DeleteFeedFollow(context.Background(), params)
	if err != nil {
		return fmt.Errorf("Error deleting %s from feed: %v", feed.Name, err)
	}
	
	fmt.Printf("You successfuly deleted %s from your feed\n", feed.Name)
	return nil
}
