package api

import (
	"net/http"
	"strconv"
	"xhl_cpa_mini/internal/config"
	"xhl_cpa_mini/internal/model"
	"xhl_cpa_mini/internal/repository"
	"xhl_cpa_mini/internal/service"
	"xhl_cpa_mini/pkg/response"

	"github.com/gin-gonic/gin"
)

// CreateFeed godoc
// @Summary      Create a new feed
// @Description  Create a new RSS feed subscription
// @Tags         feeds
// @Accept       json
// @Produce      json
// @Param        feed  body      model.Feed  true  "Feed Info"
// @Success      201   {object}  model.Feed
// @Failure      400   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Router       /api/feeds [post]
func CreateFeed(c *gin.Context) {
	var feed model.Feed
	if err := c.ShouldBindJSON(&feed); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	repo := repository.NewFeedRepository(repository.NewRepository(config.GetDB()))
	if err := repo.Create(c.Request.Context(), &feed); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, feed)
}

// GetFeeds godoc
// @Summary      List all feeds
// @Description  Get a list of all subscribed RSS feeds
// @Tags         feeds
// @Produce      json
// @Success      200  {array}   model.Feed
// @Failure      500  {object}  map[string]string
// @Router       /api/feeds [get]
func GetFeeds(c *gin.Context) {
	repo := repository.NewFeedRepository(repository.NewRepository(config.GetDB()))
	feeds, err := repo.FindAll(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, feeds)
}

// UpdateFeed godoc
// @Summary      Update a feed
// @Description  Update an existing RSS feed
// @Tags         feeds
// @Accept       json
// @Produce      json
// @Param        id    path      int         true  "Feed ID"
// @Param        feed  body      model.Feed  true  "Feed Info"
// @Success      200   {object}  model.Feed
// @Failure      400   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Router       /api/feeds/{id} [put]
func UpdateFeed(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var feed model.Feed
	if err := c.ShouldBindJSON(&feed); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	repo := repository.NewFeedRepository(repository.NewRepository(config.GetDB()))

	// Check if exists
	existingFeed, err := repo.FindByID(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Feed not found")
		return
	}

	// Update fields
	existingFeed.Name = feed.Name
	existingFeed.URL = feed.URL
	existingFeed.IsActive = feed.IsActive

	if err := repo.Update(c.Request.Context(), existingFeed); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, existingFeed)
}

// DeleteFeed godoc
// @Summary      Delete a feed
// @Description  Delete an RSS feed
// @Tags         feeds
// @Produce      json
// @Param        id   path      int  true  "Feed ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/feeds/{id} [delete]
func DeleteFeed(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	repo := repository.NewFeedRepository(repository.NewRepository(config.GetDB()))
	if err := repo.Delete(c.Request.Context(), uint(id)); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "Feed deleted"})
}

// RefreshFeeds triggers the RSS fetching process manually
// @Summary      Refresh feeds
// @Description  Trigger manual refresh of all RSS feeds
// @Tags         feeds
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /api/feeds/refresh [post]
func RefreshFeeds(c *gin.Context) {
	rssService := service.NewRSSService()

	// Run in background
	go func() {
		rssService.FetchAllFeeds(c.Copy())
	}()

	response.Success(c, gin.H{"message": "Feed refresh triggered"})
}
