package queue

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	mathrand "math/rand/v2"
	"time"

	"github.com/qlytt/qlytt/internal/domain"
)

type Service struct {
	repo      Repository
	lease     time.Duration
	retryBase time.Duration
	retryMax  time.Duration
}

func NewService(repo Repository, lease, retryBase, retryMax time.Duration) *Service {
	return &Service{repo: repo, lease: lease, retryBase: retryBase, retryMax: retryMax}
}

func (s *Service) Create(ctx context.Context, input domain.CreateJob) (domain.Job, bool, error) {
	if input.ID == "" {
		input.ID = newID()
	}
	if input.Queue == "" {
		input.Queue = "default"
	}
	if input.RunAt.IsZero() {
		input.RunAt = time.Now().UTC()
	}
	return s.repo.Create(ctx, input)
}

func (s *Service) Get(ctx context.Context, id string) (domain.Job, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, filter domain.ListJobsFilter) ([]domain.Job, error) {
	return s.repo.List(ctx, filter)
}

func (s *Service) Claim(ctx context.Context, queueName, workerID string) (domain.Job, error) {
	return s.repo.Claim(ctx, queueName, workerID, s.lease)
}

func (s *Service) PromoteScheduled(ctx context.Context) (int64, error) {
	return s.repo.PromoteScheduled(ctx, time.Now().UTC())
}

func (s *Service) Renew(ctx context.Context, messageID, workerID string, jobs []domain.LeaseRenewal) (bool, error) {
	return s.repo.RenewLeases(ctx, messageID, workerID, jobs, s.lease)
}

func (s *Service) Complete(ctx context.Context, messageID, workerID, jobID string, attempt int, token string, result []byte) (bool, error) {
	return s.repo.Complete(ctx, messageID, workerID, jobID, attempt, token, result)
}

func (s *Service) Fail(ctx context.Context, messageID, workerID, jobID string, attempt int, token, failure string) (domain.Job, bool, error) {
	next := time.Now().UTC().Add(s.backoff(attempt))
	return s.repo.Fail(ctx, messageID, workerID, jobID, attempt, token, failure, next)
}

func (s *Service) Cancel(ctx context.Context, id string) (domain.Job, error) {
	return s.repo.Cancel(ctx, id)
}

func (s *Service) Retry(ctx context.Context, id string) (domain.Job, error) {
	return s.repo.Retry(ctx, id, time.Now().UTC())
}

func (s *Service) RecoverExpired(ctx context.Context) (int, error) {
	now := time.Now().UTC()
	jobs, err := s.repo.Expired(ctx, now, 100)
	if err != nil {
		return 0, err
	}
	recovered := 0
	for _, job := range jobs {
		_, err := s.repo.RecoverExpired(ctx, job.ID, job.LeaseToken, now.Add(s.backoff(job.Attempt)))
		if err == nil {
			recovered++
			continue
		}
		if !errors.Is(err, domain.ErrStaleLease) && !errors.Is(err, domain.ErrConflict) {
			return recovered, err
		}
	}
	return recovered, nil
}

func (s *Service) Purge(ctx context.Context, successRetention, failureRetention time.Duration) (int64, error) {
	now := time.Now().UTC()
	return s.repo.Purge(ctx, now.Add(-successRetention), now.Add(-failureRetention))
}

func (s *Service) Ping(ctx context.Context) error { return s.repo.Ping(ctx) }

func (s *Service) backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	exponent := math.Pow(2, float64(attempt-1))
	limit := time.Duration(float64(s.retryBase) * exponent)
	if limit > s.retryMax || limit < 0 {
		limit = s.retryMax
	}
	if limit <= 1 {
		return limit
	}
	return time.Duration(mathrand.Int64N(int64(limit)))
}

func newID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic("qlytt: crypto/rand unavailable: " + err.Error())
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	buf := make([]byte, 36)
	hex.Encode(buf[0:8], raw[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], raw[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], raw[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], raw[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], raw[10:16])
	return string(buf)
}
