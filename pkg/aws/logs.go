// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
)

// maxLogScan bounds how many events TailLogs reads from the window.
const maxLogScan = 10000

// LogEvent is a CloudWatch Logs event.
type LogEvent struct {
	Time    time.Time `json:"time"`
	Stream  string    `json:"stream"`
	Message string    `json:"message"`
}

// LogsOptions selects TailLogs.
type LogsOptions struct {
	// Since is the look-back window. Zero means 15 minutes.
	Since time.Duration
	// Filter is a CloudWatch Logs filter pattern. Empty matches everything.
	Filter string
	// Limit is the number of newest events returned. Defaults to 100, max 1000.
	Limit int
}

// LogsResult is the tail of a log group.
type LogsResult struct {
	// Events are the newest events in chronological order.
	Events []LogEvent `json:"events"`
	// Scanned is how many matching events were read from the window.
	Scanned int `json:"scanned"`
	// Truncated reports that older events were dropped (or the scan cap was hit).
	Truncated bool `json:"truncated"`
}

// TailLogs returns the newest events of a log group within the window
// (CloudWatch Logs FilterLogEvents), oldest of those first. FilterLogEvents
// pages oldest-first, so the window is read up to 10000 events and the last
// Limit are kept.
func (c *Client) TailLogs(ctx context.Context, group string, opts LogsOptions) (*LogsResult, error) {
	limit := clampLimit(opts.Limit, 100, 1000)
	since := opts.Since
	if since <= 0 {
		since = 15 * time.Minute
	}
	in := &cloudwatchlogs.FilterLogEventsInput{
		LogGroupName: &group,
		StartTime:    ptr(time.Now().Add(-since).UnixMilli()),
	}
	if opts.Filter != "" {
		in.FilterPattern = &opts.Filter
	}
	res := &LogsResult{Events: []LogEvent{}}
	for {
		resp, err := c.logs.FilterLogEvents(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("logs FilterLogEvents: %w", err)
		}
		for _, e := range resp.Events {
			ev := LogEvent{Stream: str(e.LogStreamName), Message: str(e.Message)}
			if e.Timestamp != nil {
				ev.Time = time.UnixMilli(*e.Timestamp).UTC()
			}
			res.Events = append(res.Events, ev)
			res.Scanned++
		}
		if len(res.Events) > limit {
			res.Events = res.Events[len(res.Events)-limit:]
			res.Truncated = true
		}
		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		if res.Scanned >= maxLogScan {
			res.Truncated = true
			break
		}
		in.NextToken = resp.NextToken
	}
	return res, nil
}
