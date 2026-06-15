package scheduler

import (
	"context"
	"log/slog"
	"time"

	"github.com/qlytt/qlytt/internal/metrics"
	"github.com/qlytt/qlytt/internal/queue"
)

type Scheduler struct {
	queue            *queue.Service
	every            time.Duration
	retentionEvery   time.Duration
	successRetention time.Duration
	failureRetention time.Duration
	log              *slog.Logger
	metrics          *metrics.Metrics
	wake             chan struct{}
}

func New(q *queue.Service, every, retentionEvery, successRetention, failureRetention time.Duration, m *metrics.Metrics, log *slog.Logger) *Scheduler {
	return &Scheduler{
		queue: q, every: every, retentionEvery: retentionEvery,
		successRetention: successRetention, failureRetention: failureRetention,
		log: log, metrics: m, wake: make(chan struct{}, 1),
	}
}

func (s *Scheduler) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.every)
	defer ticker.Stop()
	retention := time.NewTicker(s.retentionEvery)
	defer retention.Stop()
	s.repair(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.repair(ctx)
		case <-s.wake:
			s.repair(ctx)
		case <-retention.C:
			count, err := s.queue.Purge(ctx, s.successRetention, s.failureRetention)
			if err != nil {
				s.log.Error("retention cleanup failed", "error", err)
			} else if count > 0 {
				s.log.Info("purged retained jobs", "count", count)
			}
		}
	}
}

func (s *Scheduler) repair(ctx context.Context) {
	promoted, err := s.queue.PromoteScheduled(ctx)
	if err != nil {
		s.log.Error("scheduled job promotion failed", "error", err)
	}
	recovered, err := s.queue.RecoverExpired(ctx)
	if err != nil {
		s.log.Error("expired lease recovery failed", "error", err)
	}
	for range recovered {
		s.metrics.JobRecovered()
	}
	if promoted > 0 || recovered > 0 {
		s.log.Debug("scheduler repaired jobs", "promoted", promoted, "recovered", recovered)
	}
}
