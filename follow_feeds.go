package main

import (
	"fmt"
	"time"
	"errors"
	"context"
	"github.com/google/uuid"
	"github.com/jhopkins2/gator/internal/database"
)

func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("Args Error: URL is only required.")
	}

	user, userErr := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if userErr != nil {
		return nil
	}

	feed, feedErr := s.db.FindFeedByURL(context.Background(), cmd.args[0])
	if feedErr != nil {
		return feedErr
	}

	feedFollowParams := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed.ID,
	}

	feedFollow, feedFollowErr := s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if feedFollowErr != nil {
		return feedFollowErr
	}
	
	fmt.Printf("%s following %s\n", feedFollow.UserName, feedFollow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return errors.New("Args Error: No arguments required")
	}

	user, userErr := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if userErr != nil {
		return userErr
	}

	followingFeeds, followingFeedErr := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if followingFeedErr != nil {
		return followingFeedErr
	}

	if len(followingFeeds) == 0 {
		fmt.Println("User is not subscribed to any feeds.")
		return nil 
	}
	
	fmt.Printf("User's, %s, subscribed feeds:\n", followingFeeds[0].UserName)
	fmt.Println("--------------------------")
	for _, following := range followingFeeds {
		fmt.Printf("%s\n", following.FeedName)
	}
	
	return nil
}
