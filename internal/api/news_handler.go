package api

import (
	"net/http"
	"strconv"
	"xhl_cpa_mini/internal/config"
	"xhl_cpa_mini/internal/repository"
	"xhl_cpa_mini/internal/worker"
	"xhl_cpa_mini/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetNews godoc
// @Summary      List news
// @Description  Get a list of news with analysis, supports pagination
// @Tags         news
// @Produce      json
// @Param        page      query     int     false  "Page number"
// @Param        page_size query     int     false  "Page size"
// @Param        feed_id   query     int     false  "Filter by Feed ID"
// @Success      200  {array}   model.News
// @Failure      500  {object}  map[string]string
// @Router       /api/news [get]
func GetNews(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	feedID, _ := strconv.Atoi(c.Query("feed_id"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	repo := repository.NewNewsRepository(repository.NewRepository(config.GetDB()))
	news, total, err := repo.FindAll(c.Request.Context(), page, pageSize, feedID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  news,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// GetNewsDetail godoc
// @Summary      Get news detail
// @Description  Get a single news article with analysis
// @Tags         news
// @Produce      json
// @Param        id   path      int  true  "News ID"
// @Success      200  {object}  model.News
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/news/{id} [get]
func GetNewsDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	repo := repository.NewNewsRepository(repository.NewRepository(config.GetDB()))
	news, err := repo.FindByID(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "News not found")
		return
	}

	response.Success(c, news)
}

// AnalyzeNews godoc
// @Summary      Trigger AI analysis for news
// @Description  Manually trigger AI analysis for a specific news article
// @Tags         news
// @Produce      json
// @Param        id   path      int  true  "News ID"
// @Success      200  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/news/{id}/analyze [post]
func AnalyzeNews(c *gin.Context) {
	id := c.Param("id")
	newsID, err := strconv.Atoi(id)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	repo := repository.NewNewsRepository(repository.NewRepository(config.GetDB()))
	_, err = repo.FindByID(c.Request.Context(), uint(newsID))
	if err != nil {
		response.Error(c, http.StatusNotFound, "News not found")
		return
	}

	// Trigger async analysis task via worker pool
	if submitted := worker.SubmitAnalysisTask(uint(newsID)); !submitted {
		response.Error(c, http.StatusServiceUnavailable, "Analysis queue is full, please try again later")
		return
	}

	response.Success(c, gin.H{"message": "Analysis task queued"})
}

// DeleteNews godoc
// @Summary      Delete news
// @Description  Delete a news article
// @Tags         news
// @Produce      json
// @Param        id   path      int  true  "News ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/news/{id} [delete]
func DeleteNews(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	repo := repository.NewNewsRepository(repository.NewRepository(config.GetDB()))
	if err := repo.Delete(c.Request.Context(), uint(id)); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "News deleted"})
}
