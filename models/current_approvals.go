package models

import "go.laravel.com/model"

func CurrentApprovals(query *model.Builder[Approval], membershipID int64) *model.Builder[Approval] {
	return query.WhereRaw(`(approvals.status <> 'pending' OR approvals.source_document_id = 0 OR EXISTS (
 SELECT d.id FROM stock_documents d WHERE d.id = approvals.source_document_id AND d.business_id = approvals.business_id
 AND d.approval_id = approvals.id AND d.status = 'pending_approval' AND d.created_by <> ? AND d.updated_by <> ?
 AND (d.kind <> 'count' OR NOT EXISTS (SELECT o.id FROM count_observations o JOIN count_sessions s ON s.id=o.session_id JOIN count_assignments a ON a.id=s.assignment_id WHERE a.count_id=d.id AND a.business_id=d.business_id AND s.member_id=?))))`, membershipID, membershipID, membershipID)
}
