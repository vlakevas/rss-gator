package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/vlakevas/rss-gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.Args) > 1 {
		return fmt.Errorf("<%s> takes only one optional argument", cmd.Name)
	}
	var limit int32

	if len(cmd.Args) == 0 {
		limit = 2
	} else {
		parsed, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
		}
		limit = int32(parsed)
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}
	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("--- %s ---\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)

		if post.PublishedAt.Valid {
			fmt.Printf("Published: %s\n", post.PublishedAt.Time.Format("Jan 02, 2006 15:04"))
		}

		if post.Description.Valid && post.Description.String != "" {
			fmt.Printf("Description: %s\n", post.Description.String)
		}

		fmt.Println()
	}

	return nil

}
