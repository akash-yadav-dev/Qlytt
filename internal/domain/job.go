package domain

import (
	"encoding/json"
	"errors"
	"time"
)

type JobState string

const (
	StateQueued    JobState = "queued"
	StateScheduled JobState = "scheduled"
	StateRunning   JobState = "running"
	StateSucceeded JobState = "succeeded"
	StateFailed    JobState = "failed"
	StateCancelled JobState = "cancelled"
	StateDead      JobState = "dead"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("state conflict")
var ErrStaleLease = errors.New("stale lease")

type Job struct {
	ID                    string          `json:"id"`
	Queue                 string          `json:"queue"`
	Name                  string          `json:"name"`
	Payload               json.RawMessage `json:"payload"`
	Result                json.RawMessage `json:"result,omitempty"`
	State                 JobState        `json:"state"`
	Priority              int             `json:"priority"`
	MaxRetries            int             `json:"maxRetries"`
	Attempt               int             `json:"attempt"`
	RunAt                 time.Time       `json:"runAt"`
	Timeout               time.Duration   `json:"-"`
	TimeoutMS             int64           `json:"timeoutMs"`
	IdempotencyKey        string          `json:"idempotencyKey,omitempty"`
	LeaseToken            string          `json:"leaseToken,omitempty"`
	LeaseExpiresAt        *time.Time      `json:"leaseExpiresAt,omitempty"`
	WorkerID              string          `json:"workerId,omitempty"`
	LastError             string          `json:"lastError,omitempty"`
	CancellationRequested bool            `json:"cancellationRequested"`
	CreatedAt             time.Time       `json:"createdAt"`
	UpdatedAt             time.Time       `json:"updatedAt"`
	StartedAt             *time.Time      `json:"startedAt,omitempty"`
	CompletedAt           *time.Time      `json:"completedAt,omitempty"`
	CancelledAt           *time.Time      `json:"cancelledAt,omitempty"`
}

type CreateJob struct {
	ID             string
	Queue          string
	Name           string
	Payload        json.RawMessage
	Priority       int
	MaxRetries     int
	RunAt          time.Time
	Timeout        time.Duration
	IdempotencyKey string
}

type ListJobsFilter struct {
	Queue  string
	State  JobState
	Limit  int
	Offset int
}

type LeaseRenewal struct {
	JobID      string `json:"jobId"`
	Attempt    int    `json:"attempt"`
	LeaseToken string `json:"leaseToken"`
}

func (j Job) DerivedState() string {
	if j.State == StateScheduled && j.Attempt > 0 {
		return "retrying"
	}
	if j.State == StateScheduled {
		return "delayed"
	}
	return string(j.State)
}
