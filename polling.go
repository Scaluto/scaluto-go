package scaluto

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	defaultPollInterval = 1 * time.Second
	defaultPollTimeout  = 120 * time.Second
)

// PollOptions configures Poll and the resource CreateAndPoll/TriggerAndPoll helpers.
type PollOptions struct {
	// Interval is the time between polls. Default 1s.
	Interval time.Duration
	// Timeout is the overall deadline, starting from the first call. Default
	// 120s. Still subject to ctx's own deadline/cancellation, if any.
	Timeout time.Duration
}

// Poll calls fetch repeatedly, waiting Interval between calls, until isDone
// reports the fetched resource reached a terminal state (success or
// failure — callers check the resource's own status/error field to tell
// those apart, same as checking it by hand would) or Timeout elapses.
//
// It respects ctx: an explicit cancellation or an earlier deadline on ctx
// stops polling immediately and returns ctx.Err() (wrapped in *TimeoutError
// for a deadline, returned as-is for an explicit Cancel).
func Poll[T any](ctx context.Context, fetch func(ctx context.Context) (T, error), isDone func(T) bool, opts PollOptions) (T, error) {
	interval := opts.Interval
	if interval <= 0 {
		interval = defaultPollInterval
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultPollTimeout
	}

	deadlineCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		resource, err := fetch(deadlineCtx)
		if err != nil {
			var zero T
			if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
				return zero, &TimeoutError{
					Message: fmt.Sprintf("polling timed out after %s without reaching a terminal state", timeout),
					Err:     err,
				}
			}
			return zero, err
		}
		if isDone(resource) {
			return resource, nil
		}

		timer := time.NewTimer(interval)
		select {
		case <-deadlineCtx.Done():
			timer.Stop()
			var zero T
			if errors.Is(deadlineCtx.Err(), context.DeadlineExceeded) && ctx.Err() == nil {
				return zero, &TimeoutError{
					Message: fmt.Sprintf("polling timed out after %s without reaching a terminal state", timeout),
					Err:     deadlineCtx.Err(),
				}
			}
			return zero, deadlineCtx.Err()
		case <-timer.C:
		}
	}
}
