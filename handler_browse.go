package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/vlakevas/rss-gator/internal/database"
)

const defaultBrowseLimit = 2

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.Args) > 1 {
		return usageError(cmd, "[limit]")
	}

	limit := int32(defaultBrowseLimit)
	if len(cmd.Args) == 1 {
		parsed, err := strconv.ParseInt(cmd.Args[0], 10, 32)
		if err != nil || parsed <= 0 {
			return fmt.Errorf("invalid limit %q: must be a positive number", cmd.Args[0])
		}
		limit = int32(parsed)
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}
	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return fmt.Errorf("couldn't get posts for %q: %w", user.Name, err)
	}

	if len(posts) == 0 {
		fmt.Println("No posts yet. Follow a feed, then run: gator agg <interval>")
		return nil
	}

	fmt.Printf("Latest posts for %s:\n", user.Name)
	for _, post := range posts {
		fmt.Println()
		fmt.Printf("  * %s\n", post.Title)
		fmt.Printf("    url:         %s\n", post.Url)
		if post.PublishedAt.Valid {
			fmt.Printf("    published:   %s\n", post.PublishedAt.Time.Format("Jan 02, 2006 15:04"))
		}
		if post.Description.Valid {
			fmt.Printf("    description: %s\n", post.Description.String)
		}
	}
	return nil
}
