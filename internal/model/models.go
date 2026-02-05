package model

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel defines the common columns for all models
type BaseModel struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User represents a system user
type User struct {
	BaseModel
	Username string `gorm:"size:255;not null;unique" json:"username"`
	Password string `gorm:"size:255;not null" json:"-"` // Store hashed password
}

// TableName overrides the table name used by User to `users`
func (User) TableName() string {
	return "users"
}

// Feed represents an RSS feed source
type Feed struct {
	BaseModel
	Name          string     `gorm:"size:255;not null" json:"name"`
	URL           string     `gorm:"size:1024;not null;unique" json:"url"`
	LastFetchedAt *time.Time `json:"last_fetched_at"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`
}

// TableName overrides the table name used by Feed to `feeds`
func (Feed) TableName() string {
	return "feeds"
}

// News represents a news article fetched from a feed
type News struct {
	BaseModel
	FeedID      uint          `gorm:"index" json:"feed_id"`
	Feed        Feed          `json:"feed,omitempty"`
	Title       string        `gorm:"size:255;not null" json:"title"`
	Link        string        `gorm:"size:1024;not null;unique" json:"link"`
	Content     string        `gorm:"type:text" json:"content"`
	PublishedAt time.Time     `json:"published_at"`
	Analysis    *NewsAnalysis `json:"analysis,omitempty"`
}

// TableName overrides the table name used by News to `news`
func (News) TableName() string {
	return "news"
}

// NewsAnalysis represents the AI analysis result for a news article
type NewsAnalysis struct {
	BaseModel
	NewsID    uint   `gorm:"uniqueIndex;not null" json:"news_id"`
	Summary   string `gorm:"type:text" json:"summary"`
	Sentiment string `gorm:"size:50" json:"sentiment"`
	Keywords  string `gorm:"type:json" json:"keywords"` // Stored as JSON string
	Category  string `gorm:"size:100" json:"category"`
}

// TableName overrides the table name used by NewsAnalysis to `news_analysis`
func (NewsAnalysis) TableName() string {
	return "news_analysis"
}
