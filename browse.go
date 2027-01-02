package main

import (
	"context"
	"strconv"
	"fmt"
	"github.com/jhopkins2/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limitBrowse := 2

	if len(cmd.args) == 1 {
		limit, err := strconv.Atoi(cmd.args[0])
		if err == nil {
			limitBrowse = limit
		}
	}

	postParams := database.GetPostsParams {
		UserID: user.ID,
		Limit: int32(limitBrowse),
	}
	
	posts, postsErr := s.db.GetPosts(context.Background(), postParams)
	if postsErr != nil {
		return fmt.Errorf("posts err: unable to retreive posts -> %w\n", postsErr)
	}

	for i, post := range posts {
		if post.Title.Valid {
			fmt.Printf("-------------------- %s -----------------------\n", post.Title.String)
		}else {
			fmt.Printf("-------------------- Post %d -----------------------\n", i)
		}

		fmt.Printf("Feed: %s\n", post.FeedName)
		fmt.Printf("URL Link: %s\n", post.Url)
		
		if post.PublishedAt.Valid {
			fmt.Printf("Publication Date: %s\n", post.PublishedAt.Time.String())
		}

		if post.Description.Valid {
			fmt.Printf("%s\n", post.Description.String)
		}
		fmt.Println("")
	}

	return nil
}
