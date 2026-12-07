package main

import (
	"net/http"
	"fmt"
	"io"
	"html"
	"context"
	"encoding/xml"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Error while building the request: %v", err)
	}
	req.Header.Set("User-Agent", "gator")
	
	// Send request
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Error while making the request: %v", err)
	}
	
	if res.StatusCode < 200 || res.StatusCode >= 300 {
    		return nil, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	// Recieve the request
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("Error while reading body: %v", err)
	}
	

	// Decode the body
	var rss_feed RSSFeed
	if err := xml.Unmarshal(body, &rss_feed); err != nil {
		return nil, fmt.Errorf("Error while decoding body: %v", err)
	}
	
	rss_feed.Channel.Title = html.UnescapeString(rss_feed.Channel.Title)
	rss_feed.Channel.Description = html.UnescapeString(rss_feed.Channel.Description)

	for i := range rss_feed.Channel.Item {
		rss_feed.Channel.Item[i].Title = html.UnescapeString(rss_feed.Channel.Item[i].Title)
		rss_feed.Channel.Item[i].Description = html.UnescapeString(rss_feed.Channel.Item[i].Description)
	}

	return &rss_feed, nil

}
