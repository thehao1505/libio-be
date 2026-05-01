package repository

import (
	"context"
	"time"

	"github.com/libio/internal/domain/entity"
)

type DailyCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type LinkStat struct {
	LinkItemID string `json:"link_item_id"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Clicks     int64  `json:"clicks"`
}

type AnalyticsRepository interface {
	RecordPageView(ctx context.Context, event *entity.PageViewEvent) error
	RecordLinkClick(ctx context.Context, event *entity.LinkClickEvent) error
	GetPageViewCount(ctx context.Context, profileID string, from, to time.Time) (int64, error)
	GetLinkClickCount(ctx context.Context, profileID string, from, to time.Time) (int64, error)
	GetDailyPageViews(ctx context.Context, profileID string, from, to time.Time) ([]DailyCount, error)
	GetDailyLinkClicks(ctx context.Context, profileID string, from, to time.Time) ([]DailyCount, error)
	GetLinkStats(ctx context.Context, profileID string, from, to time.Time) ([]LinkStat, error)
	IncrementLinkClickCount(ctx context.Context, linkID string) error
}
