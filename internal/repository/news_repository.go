package repository

import (
	"context"
	"xhl_cpa_mini/internal/model"
)

type NewsRepository interface {
	FindAll(ctx context.Context, page, pageSize int, feedID int) ([]model.News, int64, error)
	FindByID(ctx context.Context, id uint) (*model.News, error)
	Delete(ctx context.Context, id uint) error
	SaveAnalysis(ctx context.Context, analysis *model.NewsAnalysis) error
}

type newsRepository struct {
	*Repository
}

func NewNewsRepository(repo *Repository) NewsRepository {
	return &newsRepository{Repository: repo}
}

func (r *newsRepository) FindAll(ctx context.Context, page, pageSize int, feedID int) ([]model.News, int64, error) {
	var news []model.News
	var total int64

	query := r.DB.Model(&model.News{}).Preload("Feed").Preload("Analysis")

	if feedID > 0 {
		query = query.Where("feed_id = ?", feedID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("published_at desc").Offset(offset).Limit(pageSize).Find(&news).Error
	return news, total, err
}

func (r *newsRepository) FindByID(ctx context.Context, id uint) (*model.News, error) {
	var news model.News
	err := r.DB.Preload("Feed").Preload("Analysis").First(&news, id).Error
	return &news, err
}

func (r *newsRepository) Delete(ctx context.Context, id uint) error {
	return r.DB.Delete(&model.News{}, id).Error
}

func (r *newsRepository) SaveAnalysis(ctx context.Context, analysis *model.NewsAnalysis) error {
	return r.DB.Save(analysis).Error
}
