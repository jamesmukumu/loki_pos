package models

import (
	"context"
	"go.laravel.com/db"
)

func HasCounted(ctx context.Context, businessID, countID, membershipID int64) (bool, error) {
	count, err := db.Table("count_observations as o").Join("count_sessions as s", "s.id", "=", "o.session_id").Join("count_assignments as a", "a.id", "=", "s.assignment_id").WhereEq("o.business_id", businessID).WhereEq("a.count_id", countID).WhereEq("s.member_id", membershipID).Count(ctx)
	return count > 0, err
}
