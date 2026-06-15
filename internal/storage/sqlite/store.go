package sqlite

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/qlytt/qlytt/internal/domain"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}
	dsn := absolute
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	store := &Store{db: db}
	pragmas := []string{
		"PRAGMA busy_timeout = 5000",
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = ON",
		"PRAGMA synchronous = NORMAL",
	}
	for _, statement := range pragmas {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("configure sqlite: %w", err)
		}
	}
	if err := store.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) migrate(ctx context.Context) error {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		body, err := migrationFiles.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		if _, err := s.db.ExecContext(ctx, string(body)); err != nil {
			return fmt.Errorf("apply migration %s: %w", entry.Name(), err)
		}
	}
	return nil
}

func (s *Store) Close() error                   { return s.db.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }
func (s *Store) DB() *sql.DB                    { return s.db }

func (s *Store) Backup(ctx context.Context, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0o750); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}
	if _, err := os.Stat(destination); err == nil {
		return fmt.Errorf("backup destination already exists: %s", destination)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", destination); err != nil {
		return fmt.Errorf("create sqlite backup: %w", err)
	}
	return nil
}

func (s *Store) Create(ctx context.Context, input domain.CreateJob) (domain.Job, bool, error) {
	now := time.Now().UTC()
	state := domain.StateQueued
	if input.RunAt.After(now) {
		state = domain.StateScheduled
	}
	var key any
	if input.IdempotencyKey != "" {
		key = input.IdempotencyKey
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO jobs (
			id, queue, name, payload, state, priority, max_retries, attempt,
			run_at, timeout_ms, idempotency_key, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?)`,
		input.ID, input.Queue, input.Name, []byte(input.Payload), state, input.Priority,
		input.MaxRetries, millis(input.RunAt), input.Timeout.Milliseconds(), key, millis(now), millis(now))
	if err != nil {
		if input.IdempotencyKey != "" {
			job, getErr := s.getByIdempotencyKey(ctx, input.Queue, input.IdempotencyKey)
			if getErr == nil {
				return job, true, nil
			}
		}
		return domain.Job{}, false, fmt.Errorf("insert job: %w", err)
	}
	job, err := s.Get(ctx, input.ID)
	return job, false, err
}

func (s *Store) Get(ctx context.Context, id string) (domain.Job, error) {
	return scanJob(s.db.QueryRowContext(ctx, selectJob+" WHERE id = ?", id))
}

func (s *Store) getByIdempotencyKey(ctx context.Context, queue, key string) (domain.Job, error) {
	return scanJob(s.db.QueryRowContext(ctx, selectJob+" WHERE queue = ? AND idempotency_key = ?", queue, key))
}

func (s *Store) List(ctx context.Context, filter domain.ListJobsFilter) ([]domain.Job, error) {
	query := selectJob + " WHERE 1=1"
	args := make([]any, 0, 4)
	if filter.Queue != "" {
		query += " AND queue = ?"
		args = append(args, filter.Queue)
	}
	if filter.State != "" {
		query += " AND state = ?"
		args = append(args, filter.State)
	}
	if filter.Limit <= 0 || filter.Limit > 200 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, filter.Limit, filter.Offset)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()
	jobs := make([]domain.Job, 0)
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (s *Store) Claim(ctx context.Context, queue, workerID string, lease time.Duration) (domain.Job, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Job{}, err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(ctx, `
		SELECT id FROM jobs
		WHERE queue = ? AND state = 'queued' AND run_at <= ?
		ORDER BY priority DESC, run_at ASC, created_at ASC LIMIT 1`, queue, millis(time.Now().UTC())).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Job{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Job{}, fmt.Errorf("select claimable job: %w", err)
	}
	now := time.Now().UTC()
	token := randomToken()
	result, err := tx.ExecContext(ctx, `
		UPDATE jobs SET state = 'running', attempt = attempt + 1, worker_id = ?,
		lease_token = ?, lease_expires_at = ?, started_at = ?, updated_at = ?,
		cancellation_requested = 0
		WHERE id = ? AND state = 'queued'`, workerID, token, millis(now.Add(lease)), millis(now), millis(now), id)
	if err != nil {
		return domain.Job{}, fmt.Errorf("claim job: %w", err)
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return domain.Job{}, domain.ErrConflict
	}
	job, err := scanJob(tx.QueryRowContext(ctx, selectJob+" WHERE id = ?", id))
	if err != nil {
		return domain.Job{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Job{}, err
	}
	return job, nil
}

func (s *Store) PromoteScheduled(ctx context.Context, now time.Time) (int64, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE jobs SET state = 'queued', updated_at = ?
		WHERE state = 'scheduled' AND run_at <= ?`, millis(now), millis(now))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *Store) RenewLeases(ctx context.Context, messageID, workerID string, renewals []domain.LeaseRenewal, lease time.Duration) (bool, error) {
	tx, duplicate, err := s.messageTx(ctx, messageID, workerID)
	if err != nil || duplicate {
		return duplicate, err
	}
	defer tx.Rollback()
	expires := millis(time.Now().UTC().Add(lease))
	for _, renewal := range renewals {
		result, err := tx.ExecContext(ctx, `
			UPDATE jobs SET lease_expires_at = ?, updated_at = ?
			WHERE id = ? AND state = 'running' AND worker_id = ? AND attempt = ? AND lease_token = ?`,
			expires, millis(time.Now().UTC()), renewal.JobID, workerID, renewal.Attempt, renewal.LeaseToken)
		if err != nil {
			return false, err
		}
		changed, _ := result.RowsAffected()
		if changed != 1 {
			return false, domain.ErrStaleLease
		}
	}
	return false, tx.Commit()
}

func (s *Store) Complete(ctx context.Context, messageID, workerID, jobID string, attempt int, token string, result []byte) (bool, error) {
	tx, duplicate, err := s.messageTx(ctx, messageID, workerID)
	if err != nil || duplicate {
		return duplicate, err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	res, err := tx.ExecContext(ctx, `
		UPDATE jobs SET state = 'succeeded', result = ?, lease_token = NULL,
		lease_expires_at = NULL, completed_at = ?, updated_at = ?
		WHERE id = ? AND state = 'running' AND worker_id = ? AND attempt = ? AND lease_token = ?`,
		result, millis(now), millis(now), jobID, workerID, attempt, token)
	if err != nil {
		return false, err
	}
	changed, _ := res.RowsAffected()
	if changed != 1 {
		return false, domain.ErrStaleLease
	}
	return false, tx.Commit()
}

func (s *Store) Fail(ctx context.Context, messageID, workerID, jobID string, attempt int, token, failure string, next time.Time) (domain.Job, bool, error) {
	tx, duplicate, err := s.messageTx(ctx, messageID, workerID)
	if err != nil {
		return domain.Job{}, false, err
	}
	if duplicate {
		job, getErr := s.Get(ctx, jobID)
		return job, true, getErr
	}
	defer tx.Rollback()
	job, err := scanJob(tx.QueryRowContext(ctx, selectJob+" WHERE id = ?", jobID))
	if err != nil {
		return domain.Job{}, false, err
	}
	if job.State != domain.StateRunning || job.WorkerID != workerID || job.Attempt != attempt || job.LeaseToken != token {
		return domain.Job{}, false, domain.ErrStaleLease
	}
	now := time.Now().UTC()
	state := domain.StateScheduled
	runAt := millis(next)
	completedAt := any(nil)
	cancelledAt := any(nil)
	if job.CancellationRequested {
		state = domain.StateCancelled
		cancelledAt = millis(now)
		runAt = millis(job.RunAt)
	} else if job.Attempt > job.MaxRetries {
		state = domain.StateDead
		completedAt = millis(now)
		runAt = millis(job.RunAt)
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE jobs SET state = ?, run_at = ?, last_error = ?, worker_id = NULL,
		lease_token = NULL, lease_expires_at = NULL, completed_at = ?, cancelled_at = ?, updated_at = ?
		WHERE id = ?`, state, runAt, failure, completedAt, cancelledAt, millis(now), jobID)
	if err != nil {
		return domain.Job{}, false, err
	}
	updated, err := scanJob(tx.QueryRowContext(ctx, selectJob+" WHERE id = ?", jobID))
	if err != nil {
		return domain.Job{}, false, err
	}
	return updated, false, tx.Commit()
}

func (s *Store) Cancel(ctx context.Context, id string) (domain.Job, error) {
	now := time.Now().UTC()
	result, err := s.db.ExecContext(ctx, `
		UPDATE jobs SET
			state = CASE WHEN state IN ('queued','scheduled','failed','dead') THEN 'cancelled' ELSE state END,
			cancellation_requested = CASE WHEN state = 'running' THEN 1 ELSE cancellation_requested END,
			cancelled_at = CASE WHEN state IN ('queued','scheduled','failed','dead') THEN ? ELSE cancelled_at END,
			updated_at = ?
		WHERE id = ? AND state NOT IN ('succeeded','cancelled')`, millis(now), millis(now), id)
	if err != nil {
		return domain.Job{}, err
	}
	changed, _ := result.RowsAffected()
	if changed == 0 {
		job, getErr := s.Get(ctx, id)
		if getErr != nil {
			return domain.Job{}, getErr
		}
		if job.State == domain.StateSucceeded || job.State == domain.StateCancelled {
			return job, domain.ErrConflict
		}
	}
	return s.Get(ctx, id)
}

func (s *Store) Retry(ctx context.Context, id string, now time.Time) (domain.Job, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE jobs SET state = 'queued', attempt = 0, run_at = ?, last_error = NULL,
		result = NULL, completed_at = NULL, cancelled_at = NULL,
		cancellation_requested = 0, updated_at = ?
		WHERE id = ? AND state IN ('failed','dead','cancelled')`, millis(now), millis(now), id)
	if err != nil {
		return domain.Job{}, err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		if _, getErr := s.Get(ctx, id); getErr != nil {
			return domain.Job{}, getErr
		}
		return domain.Job{}, domain.ErrConflict
	}
	return s.Get(ctx, id)
}

func (s *Store) Expired(ctx context.Context, now time.Time, limit int) ([]domain.Job, error) {
	rows, err := s.db.QueryContext(ctx, selectJob+`
		WHERE state = 'running' AND lease_expires_at <= ?
		ORDER BY lease_expires_at ASC LIMIT ?`, millis(now), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := make([]domain.Job, 0)
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (s *Store) RecoverExpired(ctx context.Context, id, token string, next time.Time) (domain.Job, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Job{}, err
	}
	defer tx.Rollback()
	job, err := scanJob(tx.QueryRowContext(ctx, selectJob+" WHERE id = ?", id))
	if err != nil {
		return domain.Job{}, err
	}
	if job.State != domain.StateRunning || job.LeaseToken != token {
		return domain.Job{}, domain.ErrStaleLease
	}
	now := time.Now().UTC()
	state := domain.StateScheduled
	runAt := millis(next)
	completedAt := any(nil)
	cancelledAt := any(nil)
	if job.CancellationRequested {
		state = domain.StateCancelled
		cancelledAt = millis(now)
		runAt = millis(job.RunAt)
	} else if job.Attempt > job.MaxRetries {
		state = domain.StateDead
		completedAt = millis(now)
		runAt = millis(job.RunAt)
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE jobs SET state = ?, run_at = ?, worker_id = NULL, lease_token = NULL,
		lease_expires_at = NULL, last_error = 'lease expired', completed_at = ?, cancelled_at = ?, updated_at = ?
		WHERE id = ? AND state = 'running' AND lease_token = ?`,
		state, runAt, completedAt, cancelledAt, millis(now), id, token)
	if err != nil {
		return domain.Job{}, err
	}
	changed, _ := res.RowsAffected()
	if changed != 1 {
		return domain.Job{}, domain.ErrStaleLease
	}
	updated, err := scanJob(tx.QueryRowContext(ctx, selectJob+" WHERE id = ?", id))
	if err != nil {
		return domain.Job{}, err
	}
	return updated, tx.Commit()
}

func (s *Store) Purge(ctx context.Context, successBefore, failureBefore time.Time) (int64, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM jobs WHERE
			(state = 'succeeded' AND completed_at < ?) OR
			(state IN ('failed','dead','cancelled') AND COALESCE(completed_at, cancelled_at, updated_at) < ?)`,
		millis(successBefore), millis(failureBefore))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *Store) messageTx(ctx context.Context, messageID, workerID string) (*sql.Tx, bool, error) {
	if messageID == "" {
		return nil, false, errors.New("message id is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	result, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO worker_messages(message_id, worker_id, received_at)
		VALUES (?, ?, ?)`, messageID, workerID, millis(time.Now().UTC()))
	if err != nil {
		tx.Rollback()
		return nil, false, err
	}
	changed, _ := result.RowsAffected()
	if changed == 0 {
		tx.Rollback()
		return nil, true, nil
	}
	return tx, false, nil
}

const selectJob = `SELECT
	id, queue, name, payload, result, state, priority, max_retries, attempt,
	run_at, timeout_ms, idempotency_key, lease_token, lease_expires_at,
	worker_id, last_error, cancellation_requested, created_at, updated_at,
	started_at, completed_at, cancelled_at
FROM jobs`

type scanner interface {
	Scan(...any) error
}

func scanJob(row scanner) (domain.Job, error) {
	var job domain.Job
	var payload, result []byte
	var state string
	var idempotencyKey, leaseToken, workerID, lastError sql.NullString
	var leaseExpiresAt, startedAt, completedAt, cancelledAt sql.NullInt64
	var runAt, createdAt, updatedAt, timeoutMS int64
	var cancellationRequested int
	err := row.Scan(
		&job.ID, &job.Queue, &job.Name, &payload, &result, &state, &job.Priority,
		&job.MaxRetries, &job.Attempt, &runAt, &timeoutMS, &idempotencyKey,
		&leaseToken, &leaseExpiresAt, &workerID, &lastError, &cancellationRequested,
		&createdAt, &updatedAt, &startedAt, &completedAt, &cancelledAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Job{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Job{}, fmt.Errorf("scan job: %w", err)
	}
	job.Payload = payload
	job.Result = result
	job.State = domain.JobState(state)
	job.RunAt = fromMillis(runAt)
	job.TimeoutMS = timeoutMS
	job.Timeout = time.Duration(timeoutMS) * time.Millisecond
	job.IdempotencyKey = idempotencyKey.String
	job.LeaseToken = leaseToken.String
	job.WorkerID = workerID.String
	job.LastError = lastError.String
	job.CancellationRequested = cancellationRequested != 0
	job.CreatedAt = fromMillis(createdAt)
	job.UpdatedAt = fromMillis(updatedAt)
	job.LeaseExpiresAt = nullableTime(leaseExpiresAt)
	job.StartedAt = nullableTime(startedAt)
	job.CompletedAt = nullableTime(completedAt)
	job.CancelledAt = nullableTime(cancelledAt)
	return job, nil
}

func millis(value time.Time) int64     { return value.UTC().UnixMilli() }
func fromMillis(value int64) time.Time { return time.UnixMilli(value).UTC() }
func nullableTime(value sql.NullInt64) *time.Time {
	if !value.Valid {
		return nil
	}
	t := fromMillis(value.Int64)
	return &t
}

func randomToken() string {
	var raw [24]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic("qlytt: crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(raw[:])
}
