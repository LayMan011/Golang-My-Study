package domain

import "time"

type Statistics struct {
	ProgressAvailable           bool
	ThemesCreated               int
	ThemesCompleted             int
	ThemesCompletedRate         *float64
	ThemesAverageCompletionTime *time.Duration
}

func NewStatistics(
	themesCreated int,
	themesCompleted int,
	themesCompletedRate *float64,
	themeAverageCompletionTime *time.Duration,
) Statistics {
	return Statistics{
		ProgressAvailable:           true,
		ThemesCreated:               themesCreated,
		ThemesCompleted:             themesCompleted,
		ThemesCompletedRate:         themesCompletedRate,
		ThemesAverageCompletionTime: themeAverageCompletionTime,
	}
}
