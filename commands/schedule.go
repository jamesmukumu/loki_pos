package commands

import (
	"context"

	"app/inventoryjobs"
	"app/operations"
	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(inventoryjobs.Work{}).EveryMinute().WithoutOverlapping()
	s.Job(operations.Maintenance{}).EveryMinute().WithoutOverlapping()
	s.Job(operations.Nightly{}).DailyAt("02:00").WithoutOverlapping()
	s.Command("inspire").Hourly()

}
