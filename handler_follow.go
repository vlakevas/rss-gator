package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vlakevas/rss-gator/internal/database"
)

// getFeedByURL looks up a feed, turning "no rows" into a hint for the user.
func getFeedByURL(s *state, feedURL string) (database.Feed, error) {
	feed, err := s.db.GetFeedByUrl(context.Background(), feedURL)
	if errors.Is(err, sql.ErrNoRows) {
		return database.Feed{}, fmt.Errorf("no feed with url %q (add it: gator addfeed <name> <url>)", feedURL)
	}
	if err != nil {
		return database.Feed{}, fmt.Errorf("couldn't get feed %q: %w", feedURL, err)
	}
	return feed, nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return usageError(cmd, "<feed_url>")
	}

	feed, err := getFeedByURL(s, cmd.Args[0])
	if err != nil {
		return err
	}

	followParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	follow, err := s.db.CreateFeedFollow(context.Background(), followParams)
	if isUniqueViolation(err) {
		return fmt.Errorf("already following %q", feed.Name)
	}
	if err != nil {
		return fmt.Errorf("couldn't follow feed %q: %w", feed.Name, err)
	}

	fmt.Printf("%s is now following %q\n", follow.UserName, follow.FeedName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 0 {
		return usageError(cmd, "")
	}

	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("couldn't get followed feeds for %q: %w", user.Name, err)
	}

	if len(follows) == 0 {
		fmt.Println("Not following any feeds. Follow one: gator follow <feed_url>")
		return nil
	}

	fmt.Printf("Feeds followed by %s:\n", user.Name)
	for _, follow := range follows {
		fmt.Printf("  * %s\n", follow.FeedsName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return usageError(cmd, "<feed_url>")
	}

	feed, err := getFeedByURL(s, cmd.Args[0])
	if err != nil {
		return err
	}

	params := database.RemoveFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	removed, err := s.db.RemoveFollow(context.Background(), params)
	if err != nil {
		return fmt.Errorf("couldn't unfollow feed %q: %w", feed.Name, err)
	}
	if removed == 0 {
		return fmt.Errorf("you are not following %q", feed.Name)
	}

	fmt.Printf("%s unfollowed %q\n", user.Name, feed.Name)
	return nil
}
