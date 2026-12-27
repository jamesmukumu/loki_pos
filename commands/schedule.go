package commands

import (
	"context"

	"app/inventoryjobs"
	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(inventoryjobs.Work{}).EveryMinute().WithoutOverlapping()
	s.Command("inspire").Hourly()

}
