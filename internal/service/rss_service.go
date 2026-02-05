package service

import (
	"context"
	"log"
	"sync"
	"time"

	"xhl_cpa_mini/internal/config"
	"xhl_cpa_mini/internal/model"

	"github.com/mmcdole/gofeed"
)

type RSSService struct {
	parser *gofeed.Parser
}

func NewRSSService() *RSSService {
	return &RSSService{
		parser: gofeed.NewParser(),
	}
}

// FetchFeed fetches items from a single feed and saves new items to the database
func (s *RSSService) FetchFeed(ctx context.Context, feed *model.Feed) error {
	log.Printf("Fetching feed: %s (%s)", feed.Name, feed.URL)

	// Fetch RSS content
	parsedFeed, err := s.parser.ParseURLWithContext(feed.URL, ctx)
	if err != nil {
		log.Printf("Error parsing feed %s: %v", feed.URL, err)
		return err
	}

	db := config.GetDB()
	newCount := 0

	for _, item := range parsedFeed.Items {
		// Check if news already exists (by Link)
		var count int64
		db.Model(&model.News{}).Where("link = ?", item.Link).Count(&count)
		if count > 0 {
			continue
		}

		// Parse published date
		publishedAt := time.Now()
		if item.PublishedParsed != nil {
			publishedAt = *item.PublishedParsed
		}

		// Create News model
		news := model.News{
			FeedID:      feed.ID,
			Title:       item.Title,
			Link:        item.Link,
			Content:     item.Description, // Using Description as content for now
			PublishedAt: publishedAt,
		}

		// If full content is available in Content, use it
		if item.Content != "" {
			news.Content = item.Content
		}

		// Save to DB
		if err := db.Create(&news).Error; err != nil {
			log.Printf("Failed to save news %s: %v", news.Title, err)
			continue
		}

		// Analysis is now triggered manually from the frontend
		// worker.SubmitAnalysisTask(news.ID)

		newCount++
	}

	// Update LastFetchedAt
	now := time.Now()
	db.Model(feed).Update("last_fetched_at", now)

	log.Printf("Finished fetching feed %s. Added %d new items.", feed.Name, newCount)
	return nil
}

// FetchAllFeeds triggers fetching for all active feeds concurrently
func (s *RSSService) FetchAllFeeds(ctx context.Context) error {
	var feeds []model.Feed
	if err := config.GetDB().Where("is_active = ?", true).Find(&feeds).Error; err != nil {
		return err
	}

	// Limit concurrency to avoid resource exhaustion
	concurrencyLimit := 5
	sem := make(chan struct{}, concurrencyLimit)
	var wg sync.WaitGroup

	log.Printf("Starting concurrent fetch for %d feeds...", len(feeds))

	for _, feed := range feeds {
		wg.Add(1)
		go func(f model.Feed) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }() // Release semaphore

			if err := s.FetchFeed(ctx, &f); err != nil {
				log.Printf("Error processing feed %d: %v", f.ID, err)
			}
		}(feed)
	}

	wg.Wait()
	log.Println("All feeds processed.")
	return nil
}
