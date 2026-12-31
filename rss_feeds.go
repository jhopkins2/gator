package main

import (
	"fmt"
	"errors"
	"context"
	"net/http"
	"time"
	"io"
	"log"
	"encoding/xml"
	"html"
	"database/sql"
	"github.com/google/uuid"
	"github.com/jhopkins2/gator/internal/database"
)

type RSSItem struct{
	Title		string		`xml:"title"`
	Link		string		`xml:"link"`
	Description	string		`xml:"description"`
	PubDate		string		`xml:"pubDate"`
}

type RSSFeed struct{
	Channel struct{
		Title		string		`xml:"title"`
		Link		string		`xml:"link"`
		Description	string		`xml:"description"`
		Item		[]RSSItem	`xml:"item"`
	} `xml:"channel"`
}

func handlerFetchRSSFeeds(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("arg err: time_betweem_reqs not provided")
	}

	timeBetweenRequests, timeParseErr := time.ParseDuration(cmd.args[0])
	if timeParseErr != nil {
		return fmt.Errorf("parsing err: unable to parse arg into a time.Duration value -> %w", timeParseErr)
	}

	fmt.Printf("Collecting feeds every %s\n", cmd.args[0])

	ticker := time.NewTicker(timeBetweenRequests) 
	for ; ; <-ticker.C {
		fmt.Println("scraping....")
		rssErr := scrapeFeeds(context.Background(), s)
		if rssErr != nil {
			log.Printf("%w\n", rssErr)
		}
	}

	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return errors.New("Arg Error: Name and URL of RSS Feed required")
	}

	feedParams := database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.args[0],
		Url: cmd.args[1],
		UserID: user.ID,
	}

	feed, feedErr := s.db.CreateFeed(context.Background(), feedParams)
	if feedErr != nil {
		return feedErr
	}

	feedFollowingParams := database.CreateFeedFollowParams {
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed.ID,
	}

	_, followingErr := s.db.CreateFeedFollow(context.Background(), feedFollowingParams)
	if followingErr != nil {
		return followingErr 
	}

	fmt.Printf("User ID: %v,\t Feed Name: %s,\t URL: %s\n", feed.UserID, feed.Name, feed.Url)
	return nil
	
}

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return errors.New("Arg Error: No arguments required.")
	}
	
	feeds, feedErr := s.db.ListFeeds(context.Background())
	if feedErr != nil {
		return feedErr
	}

	if len(feeds) == 0 {
		fmt.Println("No feeds found")
		return nil
	}

	fmt.Println("List of Subscribed Feeds")
	fmt.Println("------------------------\n")
	for _, feed := range feeds {
		fmt.Printf("Feed Name: %s\n", feed.FeedName)
		fmt.Printf("Feed URL:  %s\n", feed.FeedUrl)
		fmt.Printf("User Name: %s\n", feed.UserName)
		fmt.Println("----------------------------")
	}

	return nil
}

func scrapeFeeds(ctx context.Context, s *state) error {
	nextFeed, nextFeedErr := s.db.GetNextFeedToFetch(ctx)
	if nextFeedErr != nil {
		return fmt.Errorf("next feed err: unable to fetch next feed -> %w", nextFeedErr)
	}

	// will be refactoring related query and generated code
	markFeedParams := database.MarkFeedFetchedParams {
		UpdatedAt: time.Now(),
		LastFetchedAt: sql.NullTime{
			Time: time.Now(),
			Valid: true,
		},
		ID: nextFeed.ID,
	}

	markFetchedErr := s.db.MarkFeedFetched(ctx, markFeedParams)
	if markFetchedErr != nil {
		return fmt.Errorf("mark feed err: not ablt to mark the feed, %s, as being fetched -> %w", nextFeed.Url, markFetchedErr)
	}

	rssFeed, rssFeedErr := fetchFeed(ctx, nextFeed.Url)
	if rssFeedErr != nil {
		return fmt.Errorf("http error: unable to fetch the rss feed from url, %s -> %w", nextFeed.Url, rssFeedErr)
	}

	fmt.Printf("--------- %s ----------\n", rssFeed.Channel.Title)
	for _, item := range rssFeed.Channel.Item {
		fmt.Printf("%s\t-\t%s\n", item.Title, item.PubDate)
	}

	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	// 1. Create a new Httprequest with context
	req, reqErr := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if reqErr != nil {
		return nil, reqErr
	}

	// 2. Create a new Client
	client := &http.Client{
		Timeout: time.Second * 5,
	}

	// 3. Update the request's headers
	req.Header.Set("User-Agent", "gator")

	// 4. Execute the request
	res, resErr := client.Do(req)
	if resErr != nil {
		return nil, resErr
	}

	// 5. Open the response and make sure to defer close it
	defer res.Body.Close()

	data, dataErr := io.ReadAll(res.Body)
	if dataErr != nil {
		return nil, dataErr
	}

	// 6. Pass the reader to unmarshal
	var feed RSSFeed
	if err := xml.Unmarshal(data, &feed); err != nil{
		return nil, err
	}

	// 7. Unescape characters
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

	for i, item := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(item.Title)
		feed.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}

	// 8. Return the feed	
	return &feed, nil
}
