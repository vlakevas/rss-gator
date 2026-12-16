package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/vlakevas/rss-gator/internal/database"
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

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("<%s> doesn't take arguments", cmd.Name)
	}
	MAGIC_URL_TO_CHANGE_LATER := "https://www.wagslane.dev/index.xml"

	feed, err := fetchFeed(context.Background(), MAGIC_URL_TO_CHANGE_LATER)
	if err != nil {
		return err
	}

	fmt.Printf("%+v\n", feed)
	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "gator")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("%s", res.Status)
	}

	content, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var fetchedContent RSSFeed
	if err = xml.Unmarshal(content, &fetchedContent); err != nil {
		return nil, err
	}

	unescapeFeed(&fetchedContent)

	return &fetchedContent, nil
}

func unescapeFeed(content *RSSFeed) {
	content.Channel.Title = html.UnescapeString(content.Channel.Title)
	content.Channel.Description = html.UnescapeString(content.Channel.Description)

	for index := range content.Channel.Item {
		unescapeItem(&content.Channel.Item[index])
	}

}

func unescapeItem(item *RSSItem) {
	item.Title = html.UnescapeString(item.Title)
	item.Description = html.UnescapeString(item.Description)
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("<%s> expects 2 arguments", cmd.Name)
	}
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}
	params := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
		Url:       cmd.Args[1],
		UserID:    currentUser.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), params)
	if err != nil {
		return err
	}

	follow_params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    feed.ID,
	}

	follow, err := s.db.CreateFeedFollow(context.Background(), follow_params)
	if err != nil {
		return err
	}

	fmt.Printf("Created feed -> %+v\n", feed)
	fmt.Printf("%s is now following %s\n", follow.UserName, follow.FeedName)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("<%s> doesn't take arguments", cmd.Name)
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Printf("FeedName: %s\n", feed.Name)
		fmt.Printf("FeedURL: %s\n", feed.Url)

		user, err := s.db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			return err
		}

		fmt.Printf("Created by: %s\n\n", user.Name)
	}
	return nil
}
