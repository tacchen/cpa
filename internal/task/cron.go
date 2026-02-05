package task

import (
	"context"
	"log"
	"os"

	"xhl_cpa_mini/internal/service"

	"github.com/robfig/cron/v3"
)

var Cron *cron.Cron

func StartCronJob() {
	// Initialize Cron with standard parser (supports "@hourly", etc.)
	Cron = cron.New()

	rssService := service.NewRSSService()

	// Schedule: Default to every hour ("@hourly") or use env var CRON_SCHEDULE
	// Example CRON_SCHEDULE: "0 0 * * *" (Daily at midnight) or "@every 30m"
	schedule := os.Getenv("CRON_SCHEDULE")
	if schedule == "" {
		schedule = "@hourly"
	}

	log.Printf("Scheduling RSS fetch task with schedule: %s", schedule)

	_, err := Cron.AddFunc(schedule, func() {
		log.Println("Starting scheduled RSS fetch...")
		// Use background context or create one with timeout
		ctx := context.Background()
		if err := rssService.FetchAllFeeds(ctx); err != nil {
			log.Printf("Scheduled RSS fetch failed: %v", err)
		}
	})

	if err != nil {
		log.Fatalf("Error adding cron job: %v", err)
	}

	Cron.Start()
	log.Println("Cron scheduler started")
}

func StopCronJob() {
	if Cron != nil {
		Cron.Stop()
		log.Println("Cron scheduler stopped")
	}
}
