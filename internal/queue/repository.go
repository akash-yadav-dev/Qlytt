package queue

import (
	"context"
	"time"

	"github.com/qlytt/qlytt/internal/domain"
)

type Repository interface {
	Create(context.Context, domain.CreateJob) (domain.Job, bool, error)
	Get(context.Context, string) (domain.Job, error)
	List(context.Context, domain.ListJobsFilter) ([]domain.Job, error)
	Claim(context.Context, string, string, time.Duration) (domain.Job, error)
	PromoteScheduled(context.Context, time.Time) (int64, error)
	RenewLeases(context.Context, string, string, []domain.LeaseRenewal, time.Duration) (bool, error)
	Complete(context.Context, string, string, string, int, string, []byte) (bool, error)
	Fail(context.Context, string, string, string, int, string, string, time.Time) (domain.Job, bool, error)
	Cancel(context.Context, string) (domain.Job, error)
	Retry(context.Context, string, time.Time) (domain.Job, error)
	Expired(context.Context, time.Time, int) ([]domain.Job, error)
	RecoverExpired(context.Context, string, string, time.Time) (domain.Job, error)
	Purge(context.Context, time.Time, time.Time) (int64, error)
	Ping(context.Context) error
	Close() error
}
