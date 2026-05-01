package analytics

import (
	"context"
	"strings"

	"github.com/libio/internal/domain/apperror"
	"github.com/libio/internal/domain/entity"
	"github.com/libio/internal/domain/repository"
)

// botPatterns — simple bot UA detection
var botPatterns = []string{
	"bot", "crawler", "spider", "slurp", "mediapartners", "googlebot",
	"bingbot", "yandex", "baidu", "duckduckbot", "facebookexternalhit",
}

type Usecase struct {
	analyticsRepo repository.AnalyticsRepository
	profileRepo   repository.ProfileRepository
}

func NewUsecase(
	analyticsRepo repository.AnalyticsRepository,
	profileRepo repository.ProfileRepository,
) *Usecase {
	return &Usecase{analyticsRepo: analyticsRepo, profileRepo: profileRepo}
}

func (u *Usecase) RecordPageView(ctx context.Context, in RecordPageViewInput) error {
	if isBot(in.UserAgent) {
		return nil
	}
	profile, err := u.profileRepo.FindByUsername(ctx, in.Username)
	if err != nil {
		return err
	}
	if profile == nil {
		return apperror.ErrNotFound
	}
	event := &entity.PageViewEvent{
		ProfileID: profile.ID,
		VisitorID: in.VisitorID,
		Device:    in.Device,
		Country:   in.Country,
		Referrer:  in.Referrer,
	}
	return u.analyticsRepo.RecordPageView(ctx, event)
}

func (u *Usecase) RecordLinkClick(ctx context.Context, in RecordClickInput) error {
	if isBot(in.UserAgent) {
		return nil
	}
	event := &entity.LinkClickEvent{
		LinkItemID: in.LinkItemID,
		ProfileID:  in.ProfileID,
		VisitorID:  in.VisitorID,
	}
	if err := u.analyticsRepo.RecordLinkClick(ctx, event); err != nil {
		return err
	}
	return u.analyticsRepo.IncrementLinkClickCount(ctx, in.LinkItemID)
}

func (u *Usecase) GetStats(ctx context.Context, userID, period string) (*StatsResponse, error) {
	profile, err := u.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, apperror.ErrNotFound
	}

	from, to := PeriodRange(period)

	views, err := u.analyticsRepo.GetPageViewCount(ctx, profile.ID, from, to)
	if err != nil {
		return nil, err
	}
	clicks, err := u.analyticsRepo.GetLinkClickCount(ctx, profile.ID, from, to)
	if err != nil {
		return nil, err
	}
	dailyViews, err := u.analyticsRepo.GetDailyPageViews(ctx, profile.ID, from, to)
	if err != nil {
		return nil, err
	}
	dailyClicks, err := u.analyticsRepo.GetDailyLinkClicks(ctx, profile.ID, from, to)
	if err != nil {
		return nil, err
	}

	var ctr float64
	if views > 0 {
		ctr = float64(clicks) / float64(views)
	}

	return &StatsResponse{
		TotalViews:  views,
		TotalClicks: clicks,
		CTR:         ctr,
		Period:      period,
		From:        from.Format("2006-01-02"),
		To:          to.Format("2006-01-02"),
		DailyViews:  dailyViews,
		DailyClicks: dailyClicks,
	}, nil
}

func (u *Usecase) GetLinkStats(ctx context.Context, userID, period string) (interface{}, error) {
	profile, err := u.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, apperror.ErrNotFound
	}
	from, to := PeriodRange(period)
	return u.analyticsRepo.GetLinkStats(ctx, profile.ID, from, to)
}

func isBot(ua string) bool {
	lower := strings.ToLower(ua)
	for _, p := range botPatterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}
