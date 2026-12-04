package main

import (
	"fmt"
	"context"
)

func handlerAgg(s *state, cmd command) error {
	feedURL := "https://www.wagslane.dev/index.xml"
	ptr_feed, err := fetchFeed(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("Error while getting feed: %v", err)
	}
	feed := *ptr_feed
	fmt.Printf("%+v\n", feed)
	return nil
}
