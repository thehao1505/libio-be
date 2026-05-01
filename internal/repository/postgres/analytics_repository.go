package postgres

import (
	"context"
	"time"

	"github.com/libio/internal/domain/entity"
	"github.com/libio/internal/domain/repository"
	"gorm.io/gorm"
)

type analyticsRepo struct {
	db *gorm.DB
}

func NewAnalyticsRepository(db *gorm.DB) repository.AnalyticsRepository {
	return &analyticsRepo{db: db}
}

func (r *analyticsRepo) RecordPageView(ctx context.Context, event *entity.PageViewEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *analyticsRepo) RecordLinkClick(ctx context.Context, event *entity.LinkClickEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *analyticsRepo) GetPageViewCount(ctx context.Context, profileID string, from, to time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.PageViewEvent{}).
		Where("profile_id = ? AND created_at BETWEEN ? AND ?", profileID, from, to).
		Count(&count).Error
	return count, err
}

func (r *analyticsRepo) GetLinkClickCount(ctx context.Context, profileID string, from, to time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.LinkClickEvent{}).
		Where("profile_id = ? AND created_at BETWEEN ? AND ?", profileID, from, to).
		Count(&count).Error
	return count, err
}

func (r *analyticsRepo) GetDailyPageViews(ctx context.Context, profileID string, from, to time.Time) ([]repository.DailyCount, error) {
	var rows []struct {
		Date  string `gorm:"column:date"`
		Count int64  `gorm:"column:count"`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT DATE(created_at)::text AS date, COUNT(*) AS count
		FROM page_view_events
		WHERE profile_id = ? AND created_at BETWEEN ? AND ?
		GROUP BY DATE(created_at)
		ORDER BY date ASC
	`, profileID, from, to).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]repository.DailyCount, len(rows))
	for i, row := range rows {
		result[i] = repository.DailyCount{Date: row.Date, Count: row.Count}
	}
	return result, nil
}

func (r *analyticsRepo) GetDailyLinkClicks(ctx context.Context, profileID string, from, to time.Time) ([]repository.DailyCount, error) {
	var rows []struct {
		Date  string `gorm:"column:date"`
		Count int64  `gorm:"column:count"`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT DATE(created_at)::text AS date, COUNT(*) AS count
		FROM link_click_events
		WHERE profile_id = ? AND created_at BETWEEN ? AND ?
		GROUP BY DATE(created_at)
		ORDER BY date ASC
	`, profileID, from, to).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]repository.DailyCount, len(rows))
	for i, row := range rows {
		result[i] = repository.DailyCount{Date: row.Date, Count: row.Count}
	}
	return result, nil
}

func (r *analyticsRepo) GetLinkStats(ctx context.Context, profileID string, from, to time.Time) ([]repository.LinkStat, error) {
	var rows []struct {
		LinkItemID string `gorm:"column:link_item_id"`
		Title      string `gorm:"column:title"`
		URL        string `gorm:"column:url"`
		Clicks     int64  `gorm:"column:clicks"`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT lce.link_item_id, li.title, li.url, COUNT(*) AS clicks
		FROM link_click_events lce
		JOIN link_items li ON li.id = lce.link_item_id
		WHERE lce.profile_id = ? AND lce.created_at BETWEEN ? AND ?
		GROUP BY lce.link_item_id, li.title, li.url
		ORDER BY clicks DESC
	`, profileID, from, to).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]repository.LinkStat, len(rows))
	for i, row := range rows {
		result[i] = repository.LinkStat{
			LinkItemID: row.LinkItemID,
			Title:      row.Title,
			URL:        row.URL,
			Clicks:     row.Clicks,
		}
	}
	return result, nil
}

func (r *analyticsRepo) IncrementLinkClickCount(ctx context.Context, linkID string) error {
	return r.db.WithContext(ctx).Model(&entity.LinkItem{}).
		Where("id = ?", linkID).
		UpdateColumn("click_count", gorm.Expr("click_count + 1")).Error
}
