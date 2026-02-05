package repository

import (
	"context"
	"xhl_cpa_mini/internal/model"
)

type FeedRepository interface {
	Create(ctx context.Context, feed *model.Feed) error
	FindAll(ctx context.Context) ([]model.Feed, error)
	FindByID(ctx context.Context, id uint) (*model.Feed, error)
	Update(ctx context.Context, feed *model.Feed) error
	Delete(ctx context.Context, id uint) error
}

type feedRepository struct {
	*Repository
}

func NewFeedRepository(repo *Repository) FeedRepository {
	return &feedRepository{Repository: repo}
}

func (r *feedRepository) Create(ctx context.Context, feed *model.Feed) error {
	return r.DB.Create(feed).Error
}

func (r *feedRepository) FindAll(ctx context.Context) ([]model.Feed, error) {
	var feeds []model.Feed
	err := r.DB.Find(&feeds).Error
	return feeds, err
}

func (r *feedRepository) FindByID(ctx context.Context, id uint) (*model.Feed, error) {
	var feed model.Feed
	err := r.DB.First(&feed, id).Error
	return &feed, err
}

func (r *feedRepository) Update(ctx context.Context, feed *model.Feed) error {
	return r.DB.Save(feed).Error
}

func (r *feedRepository) Delete(ctx context.Context, id uint) error {
	return r.DB.Delete(&model.Feed{}, id).Error
}
