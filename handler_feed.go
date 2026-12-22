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
	"net/url"
	"strings"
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

// httpClient has a timeout so one slow or hanging feed server can't stall agg forever.
var httpClient = &http.Client{Timeout: 10 * time.Second}

// rssTimeLayouts are the pubDate formats seen in real feeds, tried in order.
var rssTimeLayouts = []string{
	time.RFC1123Z,
	time.RFC1123,
	"Mon, 2 Jan 2006 15:04:05 -0700", // single-digit day
	"Mon, 2 Jan 2006 15:04:05 MST",
	time.RFC822Z,
	time.RFC822,
	time.RFC3339,
}

func parseRSSTime(rawTime string) sql.NullTime {
	rawTime = strings.TrimSpace(rawTime)
	for _, layout := range rssTimeLayouts {
		if t, err := time.Parse(layout, rawTime); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{}
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if errors.Is(err, sql.ErrNoRows) {
		log.Println("no feeds to fetch yet (add one: gator addfeed <name> <url>)")
		return nil
	}
	if err != nil {
		return fmt.Errorf("couldn't get next feed to fetch: %w", err)
	}

	markParams := database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		ID: feed.ID,
	}
	if err := s.db.MarkFeedFetched(context.Background(), markParams); err != nil {
		return fmt.Errorf("couldn't mark feed %q as fetched: %w", feed.Name, err)
	}

	rssFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("couldn't fetch feed %q: %w", feed.Name, err)
	}

	newPosts, alreadySaved := 0, 0
	for _, item := range rssFeed.Channel.Item {
		description := strings.TrimSpace(item.Description)
		postParams := database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title:     item.Title,
			Url:       item.Link,
			Description: sql.NullString{
				String: description,
				Valid:  description != "",
			},
			PublishedAt: parseRSSTime(item.PubDate),
			FeedID:      feed.ID,
		}

		_, err := s.db.CreatePost(context.Background(), postParams)
		if isUniqueViolation(err) {
			alreadySaved++
			continue
		}
		if err != nil {
			log.Printf("error: couldn't save post %q from feed %q: %v", item.Title, feed.Name, err)
			continue
		}
		newPosts++
	}

	log.Printf("fetched %q: %d new, %d already saved", feed.Name, newPosts, alreadySaved)
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return usageError(cmd, "<interval>  (e.g. 30s, 1m)")
	}

	interval, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("invalid interval %q: use a duration like 30s or 1m", cmd.Args[0])
	}
	if interval <= 0 {
		return fmt.Errorf("invalid interval %q: must be greater than 0", cmd.Args[0])
	}

	fmt.Printf("Collecting feeds every %s (Ctrl+C to stop)\n", interval)

	ticker := time.NewTicker(interval)
	for ; ; <-ticker.C {
		if err := scrapeFeeds(s); err != nil {
			log.Printf("error: %v", err)
		}
	}
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("couldn't build request: %w", err)
	}

	req.Header.Set("User-Agent", "gator")

	// The error from Do already names the method and URL.
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("unexpected HTTP status %s from %s", res.Status, feedURL)
	}

	content, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("couldn't read response from %s: %w", feedURL, err)
	}

	var rssFeed RSSFeed
	if err := xml.Unmarshal(content, &rssFeed); err != nil {
		return nil, fmt.Errorf("couldn't parse RSS from %s: %w", feedURL, err)
	}

	unescapeFeed(&rssFeed)

	return &rssFeed, nil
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
		return usageError(cmd, "")
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get feeds: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("No feeds yet. Add one: gator addfeed <name> <url>")
		return nil
	}

	fmt.Println("Feeds:")
	for _, feed := range feeds {
		fmt.Printf("  * %s\n", feed.Name)
		fmt.Printf("    url:      %s\n", feed.Url)
		fmt.Printf("    added by: %s\n", feed.UserName)
	}
	return nil
}

// validateFeedURL catches typos at addfeed time instead of on the first agg fetch.
func validateFeedURL(rawURL string) error {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("invalid feed url %q: must start with http:// or https://", rawURL)
	}
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		return usageError(cmd, "<name> <url>")
	}
	name, feedURL := cmd.Args[0], cmd.Args[1]

	if err := validateFeedURL(feedURL); err != nil {
		return err
	}

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       feedURL,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if isUniqueViolation(err) {
		return fmt.Errorf("a feed with url %q already exists (follow it: gator follow %s)", feedURL, feedURL)
	}
	if err != nil {
		return fmt.Errorf("couldn't create feed %q: %w", name, err)
	}

	followParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	follow, err := s.db.CreateFeedFollow(context.Background(), followParams)
	if err != nil {
		return fmt.Errorf("feed %q was added, but couldn't follow it: %w", feed.Name, err)
	}

	fmt.Printf("Added feed %q (%s)\n", feed.Name, feed.Url)
	fmt.Printf("%s is now following %q\n", follow.UserName, follow.FeedName)
	return nil
}
