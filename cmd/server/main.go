package main

import (
	"log"
	"os"

	"xhl_cpa_mini/internal/api"
	"xhl_cpa_mini/internal/config"
	"xhl_cpa_mini/internal/service"
	"xhl_cpa_mini/internal/task"
	"xhl_cpa_mini/internal/worker"
)

// @title           News Analysis System API
// @version         1.0
// @description     This is a news analysis system server.
// @host            localhost:8080
// @BasePath        /
func main() {
	// Initialize Database
	config.InitDB()

	// Start Cron Scheduler
	task.StartCronJob()
	defer task.StopCronJob()

	// Initialize Worker Pool
	// Buffer size 100, 3 workers
	analysisService := service.NewAnalysisService()
	worker.InitWorkerPool(100, 3, analysisService.AnalyzeNews)
	defer worker.ShutdownWorkerPool()

	// Setup Router
	r := api.SetupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
