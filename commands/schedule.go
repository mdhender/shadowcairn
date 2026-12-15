package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("sim:day --game=10 --days=1").DailyAt("00:05").WithoutOverlapping()
}
