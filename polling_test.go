package scaluto

import (
	"context"
	"testing"
	"time"
)

type pollResource struct {
	status string
}

func TestPoll_ReachesTerminalState(t *testing.T) {
	calls := 0
	statuses := []string{"processing", "processing", "completed"}
	fetch := func(ctx context.Context) (pollResource, error) {
		s := statuses[calls]
		calls++
		return pollResource{status: s}, nil
	}
	isDone := func(r pollResource) bool { return r.status == "completed" || r.status == "failed" }

	result, err := Poll(context.Background(), fetch, isDone, PollOptions{Interval: time.Millisecond})
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if result.status != "completed" {
		t.Errorf("status = %q", result.status)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

func TestPoll_StopsOnFailureTerminalState(t *testing.T) {
	calls := 0
	statuses := []string{"processing", "failed"}
	fetch := func(ctx context.Context) (pollResource, error) {
		s := statuses[calls]
		calls++
		return pollResource{status: s}, nil
	}
	isDone := func(r pollResource) bool { return r.status == "completed" || r.status == "failed" }

	result, err := Poll(context.Background(), fetch, isDone, PollOptions{Interval: time.Millisecond})
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if result.status != "failed" {
		t.Errorf("status = %q, want failed", result.status)
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2 (stop immediately on the terminal failure)", calls)
	}
}

func TestPoll_TimesOut(t *testing.T) {
	fetch := func(ctx context.Context) (pollResource, error) {
		return pollResource{status: "processing"}, nil
	}
	isDone := func(r pollResource) bool { return r.status == "completed" }

	_, err := Poll(context.Background(), fetch, isDone, PollOptions{Interval: 2 * time.Millisecond, Timeout: 20 * time.Millisecond})
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if !IsTimeoutError(err) {
		t.Fatalf("expected *TimeoutError, got %T: %v", err, err)
	}
}

func TestPoll_RespectsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	fetch := func(ctx context.Context) (pollResource, error) {
		calls++
		if calls == 1 {
			cancel()
		}
		return pollResource{status: "processing"}, nil
	}
	isDone := func(r pollResource) bool { return false }

	_, err := Poll(ctx, fetch, isDone, PollOptions{Interval: 50 * time.Millisecond, Timeout: 5 * time.Second})
	if err == nil {
		t.Fatal("expected an error once the context is canceled")
	}
}

func TestPoll_PropagatesFetchError(t *testing.T) {
	wantErr := &Error{StatusCode: 404, Code: CodeNotFound, Message: "gone"}
	fetch := func(ctx context.Context) (pollResource, error) { return pollResource{}, wantErr }
	isDone := func(r pollResource) bool { return true }

	_, err := Poll(context.Background(), fetch, isDone, PollOptions{})
	if err != wantErr {
		t.Fatalf("expected fetch's own error to propagate, got %v", err)
	}
}
