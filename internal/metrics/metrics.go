package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	created   atomic.Uint64
	claimed   atomic.Uint64
	completed atomic.Uint64
	failed    atomic.Uint64
	recovered atomic.Uint64
	workers   atomic.Int64
}

func (m *Metrics) JobCreated()   { m.created.Add(1) }
func (m *Metrics) JobClaimed()   { m.claimed.Add(1) }
func (m *Metrics) JobCompleted() { m.completed.Add(1) }
func (m *Metrics) JobFailed()    { m.failed.Add(1) }
func (m *Metrics) JobRecovered() { m.recovered.Add(1) }
func (m *Metrics) WorkerJoined() { m.workers.Add(1) }
func (m *Metrics) WorkerLeft()   { m.workers.Add(-1) }

func (m *Metrics) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintf(w, "# HELP qlytt_jobs_created_total Jobs accepted by the server.\n")
	fmt.Fprintf(w, "# TYPE qlytt_jobs_created_total counter\nqlytt_jobs_created_total %d\n", m.created.Load())
	fmt.Fprintf(w, "# HELP qlytt_jobs_claimed_total Job execution attempts assigned.\n")
	fmt.Fprintf(w, "# TYPE qlytt_jobs_claimed_total counter\nqlytt_jobs_claimed_total %d\n", m.claimed.Load())
	fmt.Fprintf(w, "# HELP qlytt_jobs_completed_total Jobs completed successfully.\n")
	fmt.Fprintf(w, "# TYPE qlytt_jobs_completed_total counter\nqlytt_jobs_completed_total %d\n", m.completed.Load())
	fmt.Fprintf(w, "# HELP qlytt_jobs_failed_total Failed execution attempts.\n")
	fmt.Fprintf(w, "# TYPE qlytt_jobs_failed_total counter\nqlytt_jobs_failed_total %d\n", m.failed.Load())
	fmt.Fprintf(w, "# HELP qlytt_jobs_recovered_total Jobs recovered after lease expiry.\n")
	fmt.Fprintf(w, "# TYPE qlytt_jobs_recovered_total counter\nqlytt_jobs_recovered_total %d\n", m.recovered.Load())
	fmt.Fprintf(w, "# HELP qlytt_workers_connected Connected worker processes.\n")
	fmt.Fprintf(w, "# TYPE qlytt_workers_connected gauge\nqlytt_workers_connected %d\n", m.workers.Load())
}
