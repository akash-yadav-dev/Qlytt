package domain

import "testing"

func TestDerivedState(t *testing.T) {
	tests := []struct {
		job  Job
		want string
	}{
		{Job{State: StateScheduled, Attempt: 0}, "delayed"},
		{Job{State: StateScheduled, Attempt: 1}, "retrying"},
		{Job{State: StateRunning, Attempt: 1}, "running"},
	}
	for _, test := range tests {
		if got := test.job.DerivedState(); got != test.want {
			t.Fatalf("DerivedState()=%q want %q", got, test.want)
		}
	}
}
