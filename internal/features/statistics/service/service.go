package statistics_service

import (
	"context"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	"github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/summary"
)

type StatisticsService struct {
	statisticsRepository StatisticsRepository
	lessons              summary.Client
}

type StatisticsRepository interface {
	GetThemeUsers(
		ctx context.Context,
		userID *int,
		from *time.Time,
		to *time.Time,
	) ([]domain.ThemeUser, error)
}

func NewStatisticsService(
	statisticsRepository StatisticsRepository,
	lessons summary.Client,
) *StatisticsService {
	return &StatisticsService{
		statisticsRepository: statisticsRepository,
		lessons:              lessons,
	}
}
