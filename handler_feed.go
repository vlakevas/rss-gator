package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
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

func parseRSSTime(rawTime string) sql.NullTime {
	for _, layout := range []string{time.RFC1123Z, time.RFC1123} {
		if t, err := time.Parse(layout, rawTime); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{}
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	paramsMark := database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		ID: feed.ID,
	}
	if err = s.db.MarkFeedFetched(context.Background(), paramsMark); err != nil {
		return err
	}

	rssfeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for _, item := range rssfeed.Channel.Item {

		paramsCreatePosts := database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title:     item.Title,
			Url:       item.Link,
			Description: sql.NullString{
				String: item.Description,
				Valid:  true,
			},
			PublishedAt: parseRSSTime(item.PubDate),
			FeedID:      feed.ID,
		}

		_, err := s.db.CreatePost(context.Background(), paramsCreatePosts)
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				// silent skip
			} else {
				log.Printf("unexpected error: %v", err)
			}
		}
	}

	//old printing code was here

	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("<%s> expects 1 argument", cmd.Name)
	}

	interval, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}
	if interval <= 0 {
		return fmt.Errorf("duration must be greater than 0")
	}

	ticker := time.NewTicker(interval)
	for ; ; <-ticker.C {
		if err = scrapeFeeds(s); err != nil {
			log.Printf("error scraping feeds: %v", err)
		}
	}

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

// 3 params handlers
func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("<%s> expects 2 arguments", cmd.Name)
	}

	params := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
		Url:       cmd.Args[1],
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), params)
	if err != nil {
		return err
	}

	follow_params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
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
