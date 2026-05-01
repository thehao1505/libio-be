package analytics

import "time"

type RecordPageViewInput struct {
	Username  string `json:"username" validate:"required"`
	VisitorID string `json:"visitor_id"`
	Device    string `json:"device"`
	Country   string `json:"country"`
	Referrer  string `json:"referrer"`
	UserAgent string `json:"-"`
}

type RecordClickInput struct {
	LinkItemID string `json:"link_item_id" validate:"required"`
	ProfileID  string `json:"profile_id" validate:"required"`
	VisitorID  string `json:"visitor_id"`
	UserAgent  string `json:"-"`
}

type PeriodQuery struct {
	Period string `form:"period" validate:"omitempty,oneof=today 7d 30d 90d"`
}

type StatsResponse struct {
	TotalViews  int64   `json:"total_views"`
	TotalClicks int64   `json:"total_clicks"`
	CTR         float64 `json:"ctr"`
	Period      string  `json:"period"`
	From        string  `json:"from"`
	To          string  `json:"to"`
	DailyViews  interface{} `json:"daily_views"`
	DailyClicks interface{} `json:"daily_clicks"`
}

func PeriodRange(period string) (time.Time, time.Time) {
	now := time.Now()
	switch period {
	case "today":
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), now
	case "30d":
		return now.AddDate(0, 0, -30), now
	case "90d":
		return now.AddDate(0, 0, -90), now
	default: // "7d"
		return now.AddDate(0, 0, -7), now
	}
}
