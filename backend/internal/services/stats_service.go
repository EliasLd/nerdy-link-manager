package services

import (
	"context"
	"time"

	"github.com/EliasLd/nerdy-link-manager/internal/repositories"
)

type StatsSummary struct {
	TotalClicks    int64                        `json:"total_clicks"`
	TopLinks       []repositories.LinkWithStats `json:"top_links"`
	ClicksOverTime []repositories.ClicksPoint   `json:"clicks_over_time"`
}

type StatsService struct {
	repo repositories.StatsRepository
}

func NewStatsService(repo repositories.StatsRepository) *StatsService {
	return &StatsService{repo: repo}
}

// GetSummary aggregates all-time totals and top links plus per-day counts
// for the last days window. The over-time series is zero-filled client of
// the query so the frontend chart always renders a continuous window;
// day bucketing is UTC, matching clicked_at storage.
func (s *StatsService) GetSummary(ctx context.Context, userID int64, days int) (*StatsSummary, error) {
	total, err := s.repo.TotalClicks(ctx, userID)
	if err != nil {
		return nil, err
	}

	points, err := s.repo.ClicksOverTime(ctx, userID, utcDateWindowStart(days))
	if err != nil {
		return nil, err
	}

	summary := &StatsSummary{
		TotalClicks:    total,
		TopLinks:       []repositories.LinkWithStats{},
		ClicksOverTime: []repositories.ClicksPoint{},
	}

	byDate := make(map[string]int64, len(points))
	for _, p := range points {
		byDate[p.Date] = p.Clicks
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for i := days - 1; i >= 0; i-- {
		day := today.AddDate(0, 0, -i)
		date := day.Format("2006-01-02")
		summary.ClicksOverTime = append(summary.ClicksOverTime, repositories.ClicksPoint{
			Date:   date,
			Clicks: byDate[date],
		})
	}

	summary.TopLinks, err = s.repo.TopLinks(ctx, userID, topLinksLimit)
	if err != nil {
		return nil, err
	}

	return summary, nil
}

const topLinksLimit = 10

func utcDateWindowStart(days int) string {
	return time.Now().UTC().AddDate(0, 0, -(days - 1)).Format("2006-01-02")
}
