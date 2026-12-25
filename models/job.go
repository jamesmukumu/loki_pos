package models

import (
	"time"

	"go.laravel.com/model"
)

type Job struct {
	model.Model

	ID          int64      `json:"id"`
	Queue       string     `json:"queue"`
	Payload     string     `json:"payload"`
	Attempts    int        `json:"attempts"`
	ReservedAt  *time.Time `json:"reserved_at,omitzero"`
	AvailableAt time.Time  `json:"available_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type FailedJob struct {
	model.Model

	ID         int64     `json:"id"`
	JobID      string    `json:"job_id"`
	Connection string    `json:"connection"`
	Queue      string    `json:"queue"`
	Payload    string    `json:"payload"`
	Error      string    `json:"error"`
	FailedAt   time.Time `json:"failed_at"`
}

type JobBatch struct {
	model.Model

	ID          string     `json:"id"`
	Name        *string    `json:"name,omitzero"`
	TotalJobs   int        `json:"total_jobs"`
	PendingJobs int        `json:"pending_jobs"`
	FailedJobs  int        `json:"failed_jobs"`
	Options     string     `json:"options"`
	CreatedAt   time.Time  `json:"created_at"`
	CancelledAt *time.Time `json:"cancelled_at,omitzero"`
	FinishedAt  *time.Time `json:"finished_at,omitzero"`
}

type JobBatchJob struct {
	model.Model

	BatchID string `json:"batch_id"`
	JobID   string `json:"job_id"`
	Status  string `json:"status"`
}
