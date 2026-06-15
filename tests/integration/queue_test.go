package integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/qlytt/qlytt/internal/domain"
	"github.com/qlytt/qlytt/internal/queue"
	"github.com/qlytt/qlytt/internal/storage/sqlite"
)

func TestCreateClaimAndCompleteWithFencedLease(t *testing.T) {
	service, closeStore := testService(t, 5*time.Second)
	defer closeStore()
	ctx := context.Background()

	created, duplicate, err := service.Create(ctx, domain.CreateJob{
		Queue: "default", Name: "email", Payload: json.RawMessage(`{"to":"a@example.com"}`),
		Priority: 50, MaxRetries: 3, Timeout: time.Minute, IdempotencyKey: "email-1",
	})
	if err != nil || duplicate {
		t.Fatalf("create: duplicate=%v err=%v", duplicate, err)
	}
	again, duplicate, err := service.Create(ctx, domain.CreateJob{
		Queue: "default", Name: "email", Payload: json.RawMessage(`{"to":"a@example.com"}`),
		Priority: 50, MaxRetries: 3, Timeout: time.Minute, IdempotencyKey: "email-1",
	})
	if err != nil || !duplicate || again.ID != created.ID {
		t.Fatalf("idempotency: job=%s duplicate=%v err=%v", again.ID, duplicate, err)
	}

	claimed, err := service.Claim(ctx, "default", "worker-1")
	if err != nil {
		t.Fatal(err)
	}
	if claimed.Attempt != 1 || claimed.LeaseToken == "" {
		t.Fatalf("invalid claim: %#v", claimed)
	}
	_, err = service.Complete(ctx, "message-stale", "worker-1", claimed.ID, claimed.Attempt, "wrong", []byte(`null`))
	if !errors.Is(err, domain.ErrStaleLease) {
		t.Fatalf("expected stale lease, got %v", err)
	}
	_, err = service.Complete(ctx, "message-ok", "worker-1", claimed.ID, claimed.Attempt, claimed.LeaseToken, []byte(`{"sent":true}`))
	if err != nil {
		t.Fatal(err)
	}
	completed, err := service.Get(ctx, claimed.ID)
	if err != nil || completed.State != domain.StateSucceeded {
		t.Fatalf("completion: state=%s err=%v", completed.State, err)
	}
}

func TestExpiredLeaseIsRetriedThenDead(t *testing.T) {
	service, closeStore := testService(t, time.Millisecond)
	defer closeStore()
	ctx := context.Background()
	created, _, err := service.Create(ctx, domain.CreateJob{
		Queue: "default", Name: "fragile", Payload: json.RawMessage(`{}`),
		Priority: 50, MaxRetries: 1, Timeout: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.Claim(ctx, "default", "worker-1")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Millisecond)
	if _, err := service.RecoverExpired(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := service.PromoteScheduled(ctx); err != nil {
		t.Fatal(err)
	}
	second, err := service.Claim(ctx, "default", "worker-2")
	if err != nil {
		t.Fatal(err)
	}
	if second.Attempt != first.Attempt+1 {
		t.Fatalf("attempt did not increment: first=%d second=%d", first.Attempt, second.Attempt)
	}
	time.Sleep(3 * time.Millisecond)
	if _, err := service.RecoverExpired(ctx); err != nil {
		t.Fatal(err)
	}
	final, err := service.Get(ctx, created.ID)
	if err != nil || final.State != domain.StateDead {
		t.Fatalf("expected dead job, state=%s err=%v", final.State, err)
	}
}

func TestCancelRunningJobBecomesCooperativeRequest(t *testing.T) {
	service, closeStore := testService(t, time.Second)
	defer closeStore()
	ctx := context.Background()
	created, _, err := service.Create(ctx, domain.CreateJob{
		Queue: "default", Name: "long", Payload: json.RawMessage(`{}`),
		Priority: 50, MaxRetries: 0, Timeout: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Claim(ctx, "default", "worker-1"); err != nil {
		t.Fatal(err)
	}
	cancelled, err := service.Cancel(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.State != domain.StateRunning || !cancelled.CancellationRequested {
		t.Fatalf("unexpected cancellation state: %#v", cancelled)
	}
}

func testService(t *testing.T, lease time.Duration) (*queue.Service, func()) {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "qlytt.db"))
	if err != nil {
		t.Fatal(err)
	}
	service := queue.NewService(store, lease, time.Nanosecond, time.Nanosecond)
	return service, func() { _ = store.Close() }
}
