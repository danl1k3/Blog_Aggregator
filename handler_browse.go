package main

import (
	"fmt"
	"github.com/danl1k3/blog_gator/internal/database"
	"strconv"
	"context"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2

	if len(cmd.args) > 0 {
    		parsedLimit, err := strconv.Atoi(cmd.args[0])
    		if err != nil {
        		return fmt.Errorf("invalid limit: %w", err)
    		}
    		limit = parsedLimit
	}
	getPostsParams := database.GetPostsForUserParams{
						UserID: user.ID,
						Limit: int32(limit),
					}
	
	posts, err := s.db.GetPostsForUser(context.Background(), getPostsParams)
	if err != nil {
		return fmt.Errorf("Error getting posts for %s: %v", user.Name, err)
	}

	fmt.Printf("Found %d posts for user %s:\n\n", len(posts), user.Name)

	for _, post := range posts {
    		fmt.Printf("%s from %s\n", post.PublishedAt.Time.Format("Mon Jan 2"), post.FeedName)
    		fmt.Printf("--- %s ---\n", post.Title)
    		fmt.Printf("    %v\n", post.Description.String)
    		fmt.Printf("Link: %s\n", post.Url)
    		fmt.Println("=====================================")
	}
	return nil
}
